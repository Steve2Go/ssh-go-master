package sshlib

import (
	"bytes"
	"fmt"
	"time"

	"golang.org/x/crypto/ssh"
)

// ExecuteCommand executes a command on the remote SSH server and returns the output
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func ExecuteCommand(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, command string, timeoutSeconds int) (string, error) {
	// Setup auth methods (same as InitSSH)
	auths := []ssh.AuthMethod{ssh.Password(sshPass)}

	if privateKeyContent != "" {
		pemBytes := []byte(privateKeyContent)
		signer, err := signerFromPem(pemBytes, []byte(sshPass))
		if err != nil {
			return "", fmt.Errorf("signer failed: %w", err)
		}
		auths = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	}

	// Create SSH config
	connectTimeout := 5 * time.Second
	sshConf := &ssh.ClientConfig{
		User:            sshUser,
		Timeout:         connectTimeout,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// Connect to SSH server
	var sshClient *ssh.Client
	var err error

	// If SOCKS5 address is provided, connect via SOCKS5 proxy
	if socks5ProxyAuth != "" && socks5Address != "" {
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

		// Create SOCKS5 dialer with authentication
		dialer, err := createSOCKS5Dialer(socks5Address, username, password)
		if err != nil {
			return "", fmt.Errorf("failed to create SOCKS5 dialer: %w", err)
		}

		// Dial via SOCKS5
		netConn, err := dialer.Dial("tcp", sshAddress)
		if err != nil {
			return "", fmt.Errorf("failed to dial via SOCKS5: %w", err)
		}

		// Create SSH connection over the SOCKS5 connection
		c, chans, reqs, err := ssh.NewClientConn(netConn, sshAddress, sshConf)
		if err != nil {
			netConn.Close()
			return "", fmt.Errorf("failed to create SSH connection: %w", err)
		}
		sshClient = ssh.NewClient(c, chans, reqs)
	} else {
		// Direct connection
		sshClient, err = ssh.Dial("tcp", sshAddress, sshConf)
		if err != nil {
			return "", fmt.Errorf("failed to connect to SSH server: %w", err)
		}
	}
	defer sshClient.Close()

	// Create session
	session, err := sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	// Capture stdout and stderr
	var stdoutBuf, stderrBuf bytes.Buffer
	session.Stdout = &stdoutBuf
	session.Stderr = &stderrBuf

	// Execute command with timeout
	cmdTimeout := time.Duration(timeoutSeconds) * time.Second
	if timeoutSeconds == 0 {
		cmdTimeout = 30 * time.Second // Default 30s timeout
	}

	done := make(chan error, 1)
	go func() {
		done <- session.Run(command)
	}()

	select {
	case err := <-done:
		if err != nil {
			// Command failed, include stderr in error
			stderr := stderrBuf.String()
			if stderr != "" {
				return "", fmt.Errorf("command failed: %w\nstderr: %s", err, stderr)
			}
			return "", fmt.Errorf("command failed: %w", err)
		}
	case <-time.After(cmdTimeout):
		session.Signal(ssh.SIGKILL)
		return "", fmt.Errorf("command timeout after %v", cmdTimeout)
	}

	// Return stdout (stderr is included in error if command failed)
	output := stdoutBuf.String()
	return output, nil
}

// ExecuteCommandBackground executes a command in the background (fire and forget)
// This is useful for starting services like dufs that run indefinitely
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func ExecuteCommandBackground(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, command string) error {
	// Setup auth methods (same as InitSSH)
	auths := []ssh.AuthMethod{ssh.Password(sshPass)}

	if privateKeyContent != "" {
		pemBytes := []byte(privateKeyContent)
		signer, err := signerFromPem(pemBytes, []byte(sshPass))
		if err != nil {
			return fmt.Errorf("signer failed: %w", err)
		}
		auths = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	}

	// Create SSH config
	connectTimeout := 5 * time.Second
	sshConf := &ssh.ClientConfig{
		User:            sshUser,
		Timeout:         connectTimeout,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// Connect to SSH server
	var sshClient *ssh.Client
	var err error

	// If SOCKS5 address is provided, connect via SOCKS5 proxy
	if socks5ProxyAuth != "" && socks5Address != "" {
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

		// Create SOCKS5 dialer with authentication
		dialer, err := createSOCKS5Dialer(socks5Address, username, password)
		if err != nil {
			return fmt.Errorf("failed to create SOCKS5 dialer: %w", err)
		}

		// Dial via SOCKS5
		netConn, err := dialer.Dial("tcp", sshAddress)
		if err != nil {
			return fmt.Errorf("failed to dial via SOCKS5: %w", err)
		}

		// Create SSH connection over the SOCKS5 connection
		c, chans, reqs, err := ssh.NewClientConn(netConn, sshAddress, sshConf)
		if err != nil {
			netConn.Close()
			return fmt.Errorf("failed to create SSH connection: %w", err)
		}
		sshClient = ssh.NewClient(c, chans, reqs)
	} else {
		// Direct connection
		sshClient, err = ssh.Dial("tcp", sshAddress, sshConf)
		if err != nil {
			return fmt.Errorf("failed to connect to SSH server: %w", err)
		}
	}
	defer sshClient.Close()

	// Create session
	session, err := sshClient.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	// Start command in background (don't wait for it to finish)
	// This is useful for long-running services
	err = session.Start(command)
	if err != nil {
		return fmt.Errorf("failed to start command: %w", err)
	}

	// Give it a moment to start
	time.Sleep(500 * time.Millisecond)

	// Command is now running in background on remote server
	return nil
}
