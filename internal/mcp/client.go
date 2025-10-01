package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync/atomic"
	"time"
)

// JSON-RPC 2.0 structures
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
	ID      interface{}     `json:"id"`
}

type JSONRPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// NotificationHandler is a callback for handling notifications
type NotificationHandler func(method string, params json.RawMessage)

// Client represents an MCP client
type Client struct {
	cmd                 *exec.Cmd
	stdin               io.WriteCloser
	stdout              io.ReadCloser
	stderr              io.ReadCloser
	writer              *bufio.Writer
	reader              *bufio.Reader
	requestID           atomic.Int64
	debug               bool
	notificationHandler NotificationHandler
}

// NewClient creates a new MCP client
func NewClient(command string, args []string, debug bool) (*Client, error) {
	return NewClientWithHandler(command, args, debug, nil)
}

// NewClientWithHandler creates a new MCP client with a notification handler
func NewClientWithHandler(command string, args []string, debug bool, handler NotificationHandler) (*Client, error) {
	cmd := exec.Command(command, args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	client := &Client{
		cmd:                 cmd,
		stdin:               stdin,
		stdout:              stdout,
		stderr:              stderr,
		writer:              bufio.NewWriter(stdin),
		reader:              bufio.NewReader(stdout),
		debug:               debug,
		notificationHandler: handler,
	}

	// Start stderr reader
	go client.readStderr()

	return client, nil
}

func (c *Client) readStderr() {
	scanner := bufio.NewScanner(c.stderr)
	for scanner.Scan() {
		if c.debug {
			fmt.Fprintf(os.Stderr, "[STDERR] %s\n", scanner.Text())
		}
	}
}

// Close closes the client connection
func (c *Client) Close() error {
	c.writer.Flush()
	c.stdin.Close()
	c.stdout.Close()
	c.stderr.Close()
	return c.cmd.Wait()
}

// SendRequest sends a JSON-RPC request and waits for the response
func (c *Client) SendRequest(method string, params interface{}) (*JSONRPCResponse, error) {
	id := c.requestID.Add(1)

	var paramsJSON json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal params: %w", err)
		}
		paramsJSON = data
	}

	request := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  paramsJSON,
		ID:      id,
	}

	requestBytes, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	if c.debug {
		fmt.Fprintf(os.Stderr, "[REQUEST] %s\n", string(requestBytes))
	}

	if _, err := c.writer.Write(requestBytes); err != nil {
		return nil, fmt.Errorf("failed to write request: %w", err)
	}
	if _, err := c.writer.Write([]byte("\n")); err != nil {
		return nil, fmt.Errorf("failed to write newline: %w", err)
	}
	if err := c.writer.Flush(); err != nil {
		return nil, fmt.Errorf("failed to flush writer: %w", err)
	}

	// Read response, handling notifications along the way
	timeout := time.After(30 * time.Second)

	for {
		responseChan := make(chan []byte, 1)
		errorChan := make(chan error, 1)

		go func() {
			line, err := c.reader.ReadBytes('\n')
			if err != nil {
				errorChan <- err
			} else {
				responseChan <- line
			}
		}()

		select {
		case line := <-responseChan:
			if c.debug {
				fmt.Fprintf(os.Stderr, "[RECEIVED] %s", string(line))
			}

			// First check if this is a notification (has method but no id)
			var msg json.RawMessage
			if err := json.Unmarshal(line, &msg); err != nil {
				return nil, fmt.Errorf("failed to unmarshal message: %w", err)
			}

			// Try to parse as response
			var response JSONRPCResponse
			if err := json.Unmarshal(line, &response); err == nil && response.ID != nil {
				// This is our response
				return &response, nil
			}

			// Check if it's a notification
			var notification struct {
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			if err := json.Unmarshal(line, &notification); err == nil && notification.Method != "" {
				// It's a notification
				if c.debug {
					fmt.Fprintf(os.Stderr, "[NOTIFICATION] Method: %s\n", notification.Method)
				}
				// Call the handler if set
				if c.notificationHandler != nil {
					c.notificationHandler(notification.Method, notification.Params)
				}
				continue
			}

			// Unknown message format
			return nil, fmt.Errorf("unexpected message format: %s", string(line))

		case err := <-errorChan:
			return nil, fmt.Errorf("failed to read response: %w", err)
		case <-timeout:
			return nil, fmt.Errorf("timeout waiting for response")
		}
	}
}

// Initialize sends the initialize request
func (c *Client) Initialize() error {
	response, err := c.SendRequest("initialize", map[string]interface{}{
		"clientInfo": map[string]string{
			"name":    "mcp-tester",
			"version": "0.1.0",
		},
		"capabilities": map[string]interface{}{},
		"protocolVersion": "2024-11-05",
	})
	if err != nil {
		return fmt.Errorf("initialization failed: %w", err)
	}
	if response.Error != nil {
		return fmt.Errorf("server error: %s", response.Error.Message)
	}
	return nil
}