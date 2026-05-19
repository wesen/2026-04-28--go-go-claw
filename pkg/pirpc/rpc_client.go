package pirpc

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// RPCClient is a small subprocess client for `pi --mode rpc`.
// It does not interpret pi events beyond the common frame discriminator; the
// runtime layer should persist and map raw frames according to its own schema.
type RPCClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr io.ReadCloser

	frames   chan Frame
	errs     chan error
	done     chan struct{}
	onStderr func(string)

	mu      sync.Mutex
	started bool
}

func NewRPCClient(ctx context.Context, name string, args ...string) *RPCClient {
	return &RPCClient{
		cmd:    exec.CommandContext(ctx, name, args...),
		frames: make(chan Frame, 128),
		errs:   make(chan error, 16),
		done:   make(chan struct{}),
	}
}

func (c *RPCClient) SetStderrHandler(fn func(string)) { c.onStderr = fn }
func (c *RPCClient) Frames() <-chan Frame             { return c.frames }
func (c *RPCClient) Errors() <-chan error             { return c.errs }
func (c *RPCClient) Done() <-chan struct{}            { return c.done }

func (c *RPCClient) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		return nil
	}
	stdin, err := c.cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := c.cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := c.cmd.StderrPipe()
	if err != nil {
		return err
	}
	c.stdin, c.stdout, c.stderr = stdin, stdout, stderr
	if err := c.cmd.Start(); err != nil {
		return err
	}
	c.started = true
	go c.readStdout()
	go c.readStderr()
	go c.wait()
	return nil
}

func (c *RPCClient) Send(cmd Command) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started || c.stdin == nil {
		return fmt.Errorf("pi rpc client is not started")
	}
	return WriteCommand(c.stdin, cmd)
}

// CloseStdin closes the command stream without killing the process. Use this
// when the caller wants pi to exit naturally after all accepted work is done.
func (c *RPCClient) CloseStdin() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stdin == nil {
		return nil
	}
	err := c.stdin.Close()
	c.stdin = nil
	return err
}

// Kill terminates the subprocess immediately.
func (c *RPCClient) Kill() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stdin != nil {
		_ = c.stdin.Close()
		c.stdin = nil
	}
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

// Close preserves the historical behavior of terminating the process. Prefer
// CloseStdin for graceful shutdown after a successful agent_end.
func (c *RPCClient) Close() error { return c.Kill() }

func (c *RPCClient) readStdout() {
	r := bufio.NewReaderSize(c.stdout, 1024*1024)
	for {
		f, err := ReadFrame(r)
		if f.Raw != nil {
			c.frames <- f
		}
		if err != nil {
			if err != io.EOF {
				c.errs <- err
			}
			return
		}
	}
}

func (c *RPCClient) readStderr() {
	if c.onStderr == nil {
		_, _ = io.Copy(io.Discard, c.stderr)
		return
	}
	s := bufio.NewScanner(c.stderr)
	s.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for s.Scan() {
		c.onStderr(s.Text())
	}
	if err := s.Err(); err != nil {
		c.errs <- err
	}
}

func (c *RPCClient) wait() {
	if err := c.cmd.Wait(); err != nil {
		c.errs <- err
	}
	// Do not close frames/errors here: stdout/stderr reader goroutines may still
	// be draining pipes. Consumers should use Done() as the lifecycle signal.
	close(c.done)
}
