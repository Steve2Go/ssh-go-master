package sshlib

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// FileInfo represents file metadata
type FileInfo struct {
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	IsDirectory  bool   `json:"isDirectory"`
	ModifiedTime int64  `json:"modifiedTime"` // Unix timestamp
	Permissions  string `json:"permissions"`
}

// SftpListDirectory lists files in a remote directory
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpListDirectory(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remotePath string) (string, error) {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return "", err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	entries, err := sftpClient.ReadDir(remotePath)
	if err != nil {
		return "", fmt.Errorf("failed to read directory: %w", err)
	}

	var fileInfos []FileInfo
	for _, entry := range entries {
		fileInfos = append(fileInfos, FileInfo{
			Name:         entry.Name(),
			Size:         entry.Size(),
			IsDirectory:  entry.IsDir(),
			ModifiedTime: entry.ModTime().Unix(),
			Permissions:  entry.Mode().String(),
		})
	}

	jsonData, err := json.Marshal(fileInfos)
	if err != nil {
		return "", fmt.Errorf("failed to encode file list: %w", err)
	}

	return string(jsonData), nil
}

// SftpDownloadFile downloads a file from remote to local path
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpDownloadFile(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remotePath string, localPath string) error {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	// Open remote file
	remoteFile, err := sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	// Create local file (and parent directories)
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer localFile.Close()

	// Copy data
	_, err = io.Copy(localFile, remoteFile)
	if err != nil {
		return fmt.Errorf("failed to copy file data: %w", err)
	}

	return nil
}

// SftpUploadFile uploads a file from local to remote path
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpUploadFile(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, localPath string, remotePath string) error {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	// Open local file
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	// Create remote directory if needed
	remoteDir := filepath.Dir(remotePath)
	if err := sftpClient.MkdirAll(remoteDir); err != nil {
		return fmt.Errorf("failed to create remote directory: %w", err)
	}

	// Create remote file
	remoteFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	// Copy data
	_, err = io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to copy file data: %w", err)
	}

	return nil
}

// SftpDeleteFile deletes a remote file
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpDeleteFile(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remotePath string) error {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	err = sftpClient.Remove(remotePath)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// SftpMakeDirectory creates a remote directory (recursively)
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpMakeDirectory(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remotePath string) error {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	err = sftpClient.MkdirAll(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

// SftpStat returns file info for a remote path
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpStat(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, remotePath string) (string, error) {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return "", err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	stat, err := sftpClient.Stat(remotePath)
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	fileInfo := FileInfo{
		Name:         stat.Name(),
		Size:         stat.Size(),
		IsDirectory:  stat.IsDir(),
		ModifiedTime: stat.ModTime().Unix(),
		Permissions:  stat.Mode().String(),
	}

	jsonData, err := json.Marshal(fileInfo)
	if err != nil {
		return "", fmt.Errorf("failed to encode file info: %w", err)
	}

	return string(jsonData), nil
}

// SftpRename renames/moves a remote file or directory
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func SftpRename(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string, oldPath string, newPath string) error {
	sftpClient, sshClient, err := createSftpClient(sshAddress, socks5Address, socks5ProxyAuth, sshUser, sshPass, privateKeyContent)
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer sftpClient.Close()

	err = sftpClient.Rename(oldPath, newPath)
	if err != nil {
		return fmt.Errorf("failed to rename: %w", err)
	}

	return nil
}

// createSftpClient creates an SFTP client with SSH connection
// socks5ProxyAuth format: "username:password" (e.g., "tsnet:credential" for Tailscale)
func createSftpClient(sshAddress string, socks5Address string, socks5ProxyAuth string, sshUser string, sshPass string, privateKeyContent string) (*sftp.Client, *ssh.Client, error) {
	// Setup auth methods
	auths := []ssh.AuthMethod{ssh.Password(sshPass)}

	if privateKeyContent != "" {
		pemBytes := []byte(privateKeyContent)
		signer, err := signerFromPem(pemBytes, []byte(sshPass))
		if err != nil {
			return nil, nil, fmt.Errorf("signer failed: %w", err)
		}
		auths = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	}

	// Create SSH config
	connectTimeout := 10 * time.Second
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
			return nil, nil, fmt.Errorf("failed to create SOCKS5 dialer: %w", err)
		}

		// Dial via SOCKS5
		netConn, err := dialer.Dial("tcp", sshAddress)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to dial via SOCKS5: %w", err)
		}

		// Create SSH connection over the SOCKS5 connection
		c, chans, reqs, err := ssh.NewClientConn(netConn, sshAddress, sshConf)
		if err != nil {
			netConn.Close()
			return nil, nil, fmt.Errorf("failed to create SSH connection: %w", err)
		}
		sshClient = ssh.NewClient(c, chans, reqs)
	} else {
		// Direct connection
		sshClient, err = ssh.Dial("tcp", sshAddress, sshConf)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to connect to SSH server: %w", err)
		}
	}

	// Create SFTP client
	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		sshClient.Close()
		return nil, nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	return sftpClient, sshClient, nil
}
