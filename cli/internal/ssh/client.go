package ssh

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
)

// Client wraps an SSH connection and provides convenience methods.
type Client struct {
	client *ssh.Client
	config *ssh.ClientConfig
	addr   string
}

// NewClient creates a new SSH Client configured for the given host.
func NewClient(host string, port int, user string) *Client {
	if port == 0 {
		port = 22
	}
	return &Client{
		addr: fmt.Sprintf("%s:%d", host, port),
		config: &ssh.ClientConfig{
			User:            user,
			HostKeyCallback: ssh.InsecureIgnoreHostKey(),
			Timeout:         10 * time.Second,
		},
	}
}

// WithPassword configures the client to authenticate with a password.
func (c *Client) WithPassword(password string) *Client {
	c.config.Auth = append(c.config.Auth, ssh.Password(password))
	return c
}

// WithKeyFile configures the client to authenticate with a private key file.
func (c *Client) WithKeyFile(keyPath string) error {
	expanded := keyPath
	if len(keyPath) > 0 && keyPath[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cannot expand home dir: %w", err)
		}
		expanded = filepath.Join(home, keyPath[1:])
	}

	keyData, err := os.ReadFile(expanded)
	if err != nil {
		return fmt.Errorf("failed to read key file %s: %w", expanded, err)
	}
	signer, err := ssh.ParsePrivateKey(keyData)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}
	c.config.Auth = append(c.config.Auth, ssh.PublicKeys(signer))
	return nil
}

// Connect establishes the SSH connection to the remote host.
func (c *Client) Connect() error {
	conn, err := ssh.Dial("tcp", c.addr, c.config)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", c.addr, err)
	}
	c.client = conn
	return nil
}

// RunCommand executes a command on the remote host and returns its combined
// output.
func (c *Client) RunCommand(command string) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("not connected; call Connect() first")
	}
	session, err := c.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w\noutput: %s", err, string(output))
	}
	return string(output), nil
}

// CopyFile copies a local file to the remote host using SCP over an SSH
// session. The remote path must include the target filename.
func (c *Client) CopyFile(localPath, remotePath string) error {
	if c.client == nil {
		return fmt.Errorf("not connected; call Connect() first")
	}

	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat local file: %w", err)
	}

	session, err := c.client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	remoteFile := filepath.Base(remotePath)
	remoteDir := filepath.Dir(remotePath)

	pipe, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdin pipe: %w", err)
	}

	go func() {
		defer pipe.Close()
		fmt.Fprintf(pipe, "C0644 %d %s\n", stat.Size(), remoteFile)
		io.Copy(pipe, f)
		fmt.Fprint(pipe, "\x00")
	}()

	if err := session.Run("scp -t " + remoteDir); err != nil {
		return fmt.Errorf("scp failed: %w", err)
	}
	return nil
}

// Close terminates the SSH connection.
func (c *Client) Close() error {
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}

// IsConnected returns true if the client has an active connection. It performs
// a lightweight check by sending a keepalive request.
func (c *Client) IsConnected() bool {
	if c.client == nil {
		return false
	}
	_, _, err := c.client.Conn.SendRequest("keepalive@openssh.com", true, nil)
	return err == nil
}

// DialTimeout sets a custom connection timeout for the SSH client.
func (c *Client) DialTimeout(timeout time.Duration) {
	c.config.Timeout = timeout
}

// Ensure net import is used (for documentation / future expansion).
var _ = net.Dial
