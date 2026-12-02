// Package tunnel implements a local port-forward through an SSH server. The
// database drivers only see a local TCP address, so no driver-specific code is
// needed to support remote databases behind a bastion host.
package tunnel

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Tunnel owns the SSH client and the local listener.
type Tunnel struct {
	listener net.Listener
	client   *ssh.Client
	closers  []io.Closer
	once     sync.Once
	wg       sync.WaitGroup
}

// Start opens the SSH connection and a local listener that forwards to
// targetHost:targetPort. It returns the local address the DB driver must use.
func Start(ctx context.Context, cfg adapter.SSHConfig, targetHost string, targetPort int) (*Tunnel, string, int, error) {
	methods, closers, err := authMethods(cfg)
	if err != nil {
		for _, closer := range closers {
			closer.Close()
		}
		return nil, "", 0, err
	}

	hostKey, err := hostKeyCallback(cfg)
	if err != nil {
		for _, closer := range closers {
			closer.Close()
		}
		return nil, "", 0, err
	}

	user := cfg.User
	if user == "" {
		user = os.Getenv("USER")
	}
	clientConfig := &ssh.ClientConfig{
		User:            user,
		Auth:            methods,
		HostKeyCallback: hostKey,
		Timeout:         15 * time.Second,
	}

	port := cfg.Port
	if port == 0 {
		port = 22
	}
	sshAddress := net.JoinHostPort(cfg.Host, fmt.Sprint(port))

	type dialResult struct {
		client *ssh.Client
		err    error
	}
	result := make(chan dialResult, 1)
	go func() {
		client, err := ssh.Dial("tcp", sshAddress, clientConfig)
		result <- dialResult{client: client, err: err}
	}()

	var client *ssh.Client
	select {
	case res := <-result:
		if res.err != nil {
			for _, closer := range closers {
				closer.Close()
			}
			return nil, "", 0, fmt.Errorf("connect SSH to %s: %w", sshAddress, res.err)
		}
		client = res.client
	case <-ctx.Done():
		for _, closer := range closers {
			closer.Close()
		}
		return nil, "", 0, ctx.Err()
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		client.Close()
		for _, closer := range closers {
			closer.Close()
		}
		return nil, "", 0, fmt.Errorf("create local listener: %w", err)
	}

	tunnel := &Tunnel{
		listener: listener,
		client:   client,
		closers:  closers,
	}
	target := net.JoinHostPort(targetHost, fmt.Sprint(targetPort))
	go tunnel.serve(target)

	localPort := listener.Addr().(*net.TCPAddr).Port
	return tunnel, "127.0.0.1", localPort, nil
}

func (t *Tunnel) serve(target string) {
	for {
		local, err := t.listener.Accept()
		if err != nil {
			return
		}
		remote, err := t.client.Dial("tcp", target)
		if err != nil {
			local.Close()
			continue
		}
		t.wg.Add(1)
		go func() {
			defer t.wg.Done()
			copyBoth(local, remote)
		}()
	}
}

func copyBoth(client, upstream net.Conn) {
	// Finish as soon as either direction closes; waiting for both copies would
	// deadlock when one side half-closes its connection.
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(upstream, client)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, upstream)
		done <- struct{}{}
	}()
	<-done
	client.Close()
	upstream.Close()
}

// Close stops forwarding and releases all resources. It is idempotent.
func (t *Tunnel) Close() error {
	var result error
	t.once.Do(func() {
		result = t.listener.Close()
		if err := t.client.Close(); err != nil && result == nil {
			result = err
		}
		for _, closer := range t.closers {
			closer.Close()
		}
		t.wg.Wait()
	})
	return result
}

func authMethods(cfg adapter.SSHConfig) ([]ssh.AuthMethod, []io.Closer, error) {
	var methods []ssh.AuthMethod
	var closers []io.Closer
	mode := cfg.Auth
	if mode == "" {
		mode = "auto"
	}

	addAgent := func() bool {
		socket := os.Getenv("SSH_AUTH_SOCK")
		if socket == "" {
			return false
		}
		conn, err := net.Dial("unix", socket)
		if err != nil {
			return false
		}
		closers = append(closers, conn)
		methods = append(methods, ssh.PublicKeysCallback(agent.NewClient(conn).Signers))
		return true
	}

	addKey := func() bool {
		if cfg.KeyPath == "" {
			return false
		}
		data, err := os.ReadFile(expandHome(cfg.KeyPath))
		if err != nil {
			return false
		}
		var signer ssh.Signer
		if cfg.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(data, []byte(cfg.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(data)
		}
		if err != nil {
			return false
		}
		methods = append(methods, ssh.PublicKeys(signer))
		return true
	}

	addPassword := func() bool {
		if cfg.Password == "" {
			return false
		}
		methods = append(methods, ssh.Password(cfg.Password))
		return true
	}

	switch mode {
	case "agent":
		if !addAgent() {
			return nil, closers, fmt.Errorf("ssh-agent unavailable (SSH_AUTH_SOCK)")
		}
	case "key":
		if !addKey() {
			return nil, closers, fmt.Errorf("could not load the private key %q", cfg.KeyPath)
		}
	case "password":
		if !addPassword() {
			return nil, closers, fmt.Errorf("SSH password is missing")
		}
	case "auto":
		addAgent()
		addKey()
		addPassword()
	default:
		return nil, closers, fmt.Errorf("unknown SSH authentication method: %q", mode)
	}

	if len(methods) == 0 {
		return nil, closers, fmt.Errorf("no SSH authentication methods available")
	}
	return methods, closers, nil
}

func hostKeyCallback(cfg adapter.SSHConfig) (ssh.HostKeyCallback, error) {
	if cfg.Insecure {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	path := cfg.KnownHosts
	if path == "" {
		path = "~/.ssh/known_hosts"
	}
	path = expandHome(path)
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("known_hosts not found at %s (use insecure: true for tests only)", path)
	}
	return knownhosts.New(path)
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}
	return path
}
