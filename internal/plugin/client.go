// Package plugin implements database adapters supplied by external
// executables speaking JSON-RPC 2.0 over stdin/stdout.
package plugin

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/DONMARCORS/dbm-tui/pkg/pluginapi"
)

// Client owns one plugin process.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Reader

	mu       sync.Mutex
	nextID   int
	waiting  chan pluginapi.Response
	closed   bool
	initInfo pluginapi.InitializeResult
}

// Start launches the plugin at path and performs the initialize handshake.
func Start(path string) (*Client, error) {
	return StartWithEnv(path, nil)
}

// StartWithEnv is like Start but adds environment variables to the child.
// It is mainly useful for tests that use a test binary as a fake plugin.
func StartWithEnv(path string, env []string) (*Client, error) {
	cmd := exec.Command(path)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start plugin %s: %w", path, err)
	}

	client := &Client{
		cmd:     cmd,
		stdin:   stdin,
		reader:  bufio.NewReader(stdout),
		waiting: make(chan pluginapi.Response, 8),
	}
	go client.readLoop()

	var info pluginapi.InitializeResult
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Call(ctx, pluginapi.MethodInitialize, struct{}{}, &info); err != nil {
		client.Close()
		return nil, err
	}
	if info.Protocol != pluginapi.ProtocolVersion {
		client.Close()
		return nil, fmt.Errorf("plugin %s usa protocolo %d, se esperaba %d", path, info.Protocol, pluginapi.ProtocolVersion)
	}
	client.initInfo = info
	return client, nil
}

func (c *Client) readLoop() {
	for {
		line, err := c.reader.ReadBytes('\n')
		if err != nil {
			return
		}
		var response pluginapi.Response
		if err := json.Unmarshal(line, &response); err == nil {
			c.waiting <- response
		}
	}
}

// InitInfo returns the result of the initialize handshake.
func (c *Client) InitInfo() pluginapi.InitializeResult { return c.initInfo }

// Call sends a request and waits for its response.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("plugin cerrado")
	}

	c.nextID++
	id := c.nextID
	var rawParams json.RawMessage
	if params != nil {
		encoded, err := json.Marshal(params)
		if err != nil {
			return err
		}
		rawParams = encoded
	}
	request := pluginapi.Request{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  rawParams,
	}
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return err
	}

	for {
		select {
		case response := <-c.waiting:
			if response.ID != id {
				continue
			}
			if response.Error != nil {
				return response.Error
			}
			if result != nil && len(response.Result) > 0 {
				return json.Unmarshal(response.Result, result)
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Close terminates the plugin process. It is idempotent.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	c.stdin.Close()
	_ = c.cmd.Process.Kill()
	_ = c.cmd.Wait()
	return nil
}
