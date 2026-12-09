package check

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"bonkey-watchdog/internal/policy"
)

// DialFunc opens a connection. Tests inject a fake one.
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// TCPConfig configures NewTCP.
type TCPConfig struct {
	Addr    string // host:port
	Timeout time.Duration
	Dial    DialFunc // optional; defaults to a real network dial
}

// TCP passes when a TCP connection to Addr can be opened within Timeout.
// Added by the network team for the upstream-db cutover.
type TCP struct {
	addr    string
	timeout time.Duration
	dial    DialFunc
}

// NewTCP validates cfg and returns a TCP check.
func NewTCP(cfg TCPConfig) (*TCP, error) {
	if _, _, err := net.SplitHostPort(cfg.Addr); err != nil {
		return nil, fmt.Errorf("tcp check: target must be host:port, got %q: %w", cfg.Addr, err)
	}
	if cfg.Timeout <= 0 {
		return nil, errors.New("tcp check: timeout must be positive")
	}
	if cfg.Dial == nil {
		cfg.Dial = func(_ context.Context, network, addr string) (net.Conn, error) {
			return net.Dial(network, addr)
		}
	}
	return &TCP{addr: cfg.Addr, timeout: cfg.Timeout, dial: cfg.Dial}, nil
}

func newTCPFromSpec(spec policy.CheckSpec) (Checker, error) {
	return NewTCP(TCPConfig{Addr: spec.Target, Timeout: Timeout(spec)})
}

// Check implements Checker.
func (t *TCP) Check(ctx context.Context) Result {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	conn, err := t.dial(ctx, "tcp", t.addr)
	if err != nil {
		return Result{Detail: fmt.Sprintf("dial %s: %v", t.addr, err)}
	}
	_ = conn.Close()
	return Result{OK: true, Detail: "connected to " + t.addr}
}
