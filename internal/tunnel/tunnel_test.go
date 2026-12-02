package tunnel_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/DONMARCORS/dbm-tui/internal/adapter"
	"github.com/DONMARCORS/dbm-tui/internal/tunnel"

	"golang.org/x/crypto/ssh"
)

func startSSHServer(t *testing.T) (port int, hostKey ssh.PublicKey) {
	t.Helper()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	hostKey, err = ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}

	serverConfig := &ssh.ServerConfig{
		PasswordCallback: func(conn ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if conn.User() == "test" && string(password) == "secret" {
				return nil, nil
			}
			return nil, fmt.Errorf("invalid credentials")
		},
	}
	serverConfig.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleSSHConn(conn, serverConfig)
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, hostKey
}

func handleSSHConn(conn net.Conn, config *ssh.ServerConfig) {
	sshConn, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		conn.Close()
		return
	}
	defer sshConn.Close()
	go ssh.DiscardRequests(requests)

	for newChannel := range channels {
		if newChannel.ChannelType() != "direct-tcpip" {
			newChannel.Reject(ssh.UnknownChannelType, "direct-tcpip only")
			continue
		}
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		go ssh.DiscardRequests(channelRequests)

		var payload struct {
			Host       string
			Port       uint32
			OriginHost string
			OriginPort uint32
		}
		if err := ssh.Unmarshal(newChannel.ExtraData(), &payload); err != nil {
			channel.Close()
			continue
		}
		upstream, err := net.Dial("tcp", net.JoinHostPort(payload.Host, fmt.Sprint(payload.Port)))
		if err != nil {
			channel.Close()
			continue
		}
		go func() {
			defer channel.Close()
			_, _ = io.Copy(channel, upstream)
		}()
		go func() {
			defer upstream.Close()
			_, _ = io.Copy(upstream, channel)
		}()
	}
}

func startEchoServer(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = io.WriteString(conn, "hola-desde-la-bd")
			}()
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port
}

func TestPasswordAuthAndPortForward(t *testing.T) {
	sshPort, _ := startSSHServer(t)
	targetPort := startEchoServer(t)

	cfg := adapter.SSHConfig{
		Enabled:  true,
		Host:     "127.0.0.1",
		Port:     sshPort,
		User:     "test",
		Auth:     "password",
		Password: "secret",
		Insecure: true,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tunnelInstance, host, port, err := tunnel.Start(ctx, cfg, "127.0.0.1", targetPort)
	if err != nil {
		t.Fatal(err)
	}
	defer tunnelInstance.Close()

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, fmt.Sprint(port)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hola-desde-la-bd" {
		t.Fatalf("datos = %q, want hola-desde-la-bd", data)
	}
}

func TestStrictHostKeyRequiresKnownHosts(t *testing.T) {
	sshPort, _ := startSSHServer(t)
	cfg := adapter.SSHConfig{
		Enabled:    true,
		Host:       "127.0.0.1",
		Port:       sshPort,
		User:       "test",
		Auth:       "password",
		Password:   "secret",
		KnownHosts: filepath.Join(t.TempDir(), "no_existe"),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, _, err := tunnel.Start(ctx, cfg, "127.0.0.1", 1234); err == nil {
		t.Fatal("missing known_hosts should fail")
	}
}

func TestBadPasswordFails(t *testing.T) {
	sshPort, _ := startSSHServer(t)
	cfg := adapter.SSHConfig{
		Enabled:  true,
		Host:     "127.0.0.1",
		Port:     sshPort,
		User:     "test",
		Auth:     "password",
		Password: "wrong",
		Insecure: true,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, _, err := tunnel.Start(ctx, cfg, "127.0.0.1", 1234); err == nil {
		t.Fatal("wrong password should fail")
	}
}
