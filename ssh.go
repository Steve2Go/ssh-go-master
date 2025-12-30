package sshlib

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"
)

var sshConf *ssh.ClientConfig
var sshConn *ssh.Client
var err error

const timeout time.Duration = 5 * time.Second

// InitSSH establishes an SSH connection and sets up a port forward
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func InitSSH(sshAddress string, socks5ProxyAddress string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remoteAddr string, localAddr string) {
	auths := []ssh.AuthMethod{ssh.Password(sshPass)}

	if privateKeyContent != "" {
		pemBytes := []byte(privateKeyContent)
		signer, err := signerFromPem(pemBytes, []byte(sshPass))
		if err != nil {
			fmt.Println("signer failed ", err)
			return
		}
		auths = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	}

	sshConf = &ssh.ClientConfig{
		User:            sshUser,
		Timeout:         timeout,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	
	// If we need to connect via a SOCKS5 proxy (e.g., Tailscale)
	if socks5ProxyAuth != "" && socks5ProxyAddress != "" {
		// Parse username:password from socks5ProxyAuth
		username := ""
		password := ""
		for i := 0; i < len(socks5ProxyAuth); i++ {
			if socks5ProxyAuth[i] == ':' {
				username = socks5ProxyAuth[:i]
				password = socks5ProxyAuth[i+1:]
				break
			}
		}
		
		// Create authenticated SOCKS5 dialer
		dialer, err := createSOCKS5Dialer(socks5ProxyAddress, username, password)
		if err != nil {
			fmt.Println("failed to create SOCKS5 dialer: ", err)
			return
		}
		
		// Dial SSH via SOCKS5
		netConn, err := dialer.Dial("tcp", sshAddress)
		if err != nil {
			fmt.Println("error dialing via SOCKS5: ", err)
			return
		}
		
		// Create SSH connection over the SOCKS5 connection
		c, chans, reqs, err := ssh.NewClientConn(netConn, sshAddress, sshConf)
		if err != nil {
			netConn.Close()
			fmt.Println("error creating SSH connection: ", err)
			return
		}
		sshConn = ssh.NewClient(c, chans, reqs)
	} else {
		// Direct SSH connection (no proxy)
		sshConn, err = ssh.Dial("tcp", sshAddress, sshConf)
		if err != nil {
			fmt.Println("error tunnel to server: ", err)
			return
		}
	}
	
	defer sshConn.Close()

	fmt.Println("connected to ssh server")

	// Start port forwarding
	go func() {
		listener, err := net.Listen("tcp", localAddr)
		if err != nil {
			fmt.Println("failed to listen on local address:", err)
			return
		}
		defer listener.Close()
		
		fmt.Printf("Port forward active: %s → %s\n", localAddr, remoteAddr)
		
		for {
			localConn, err := listener.Accept()
			if err != nil {
				fmt.Println("failed to accept connection:", err)
				continue
			}
			
			go handlePortForward(localConn, remoteAddr)
		}
	}()
	
	go handleReconnects(sshAddress, socks5ProxyAddress, socks5ProxyAuth)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}

func handlePortForward(localConn net.Conn, remoteAddr string) {
	defer localConn.Close()
	
	remoteConn, err := sshConn.Dial("tcp", remoteAddr)
	if err != nil {
		fmt.Println("failed to dial remote address:", err)
		return
	}
	defer remoteConn.Close()
	
	// Bidirectional copy
	done := make(chan struct{}, 2)
	
	go func() {
		io.Copy(remoteConn, localConn)
		done <- struct{}{}
	}()
	
	go func() {
		io.Copy(localConn, remoteConn)
		done <- struct{}{}
	}()
	
	<-done
}

func handleReconnects(sshAddress string, socks5ProxyAddress string, socks5ProxyAuth string) {
	// Periodically check the connection to google.com
	for {
		err := checkConnection(sshConn)
		if err != nil {
			fmt.Println("SSH tunnel lost or cannot reach google.com:", err)
			
			// Reconnect logic
			if socks5ProxyAuth != "" && socks5ProxyAddress != "" {
				username := ""
				password := ""
				for i := 0; i < len(socks5ProxyAuth); i++ {
					if socks5ProxyAuth[i] == ':' {
						username = socks5ProxyAuth[:i]
						password = socks5ProxyAuth[i+1:]
						break
					}
				}
				
				dialer, err := createSOCKS5Dialer(socks5ProxyAddress, username, password)
				if err != nil {
					println("Failed to create SOCKS5 dialer:" + err.Error())
					return
				}
				
				netConn, err := dialer.Dial("tcp", sshAddress)
				if err != nil {
					println("Failed to dial via SOCKS5:" + err.Error())
					return
				}
				
				c, chans, reqs, err := ssh.NewClientConn(netConn, sshAddress, sshConf)
				if err != nil {
					netConn.Close()
					println("Failed to reconnect:" + err.Error())
					return
				}
				sshConn = ssh.NewClient(c, chans, reqs)
			} else {
				sshConn, err = ssh.Dial("tcp", sshAddress, sshConf)
				if err != nil {
					println("Failed to reconnect:" + err.Error())
					return
				}
			}
		} else {
			fmt.Println("SSH tunnel is active and google.com is reachable.")
		}
		time.Sleep(10 * time.Second)
	}
}

func checkConnection(sshConn *ssh.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	conn, err := sshConn.DialContext(ctx, "tcp", "google.com:80")
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}
