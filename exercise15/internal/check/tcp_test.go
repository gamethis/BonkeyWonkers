package check

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestTCP(t *testing.T) {
	tests := []struct {
		name   string
		dial   DialFunc
		wantOK bool
	}{
		{
			name: "connects",
			dial: func(context.Context, string, string) (net.Conn, error) {
				c, _ := net.Pipe()
				return c, nil
			},
			wantOK: true,
		},
		{
			name: "refused",
			dial: func(context.Context, string, string) (net.Conn, error) {
				return nil, errors.New("connection refused")
			},
		},
		{
			name: "hangs until the deadline",
			dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewTCP(TCPConfig{Addr: "db:5432", Timeout: 20 * time.Millisecond, Dial: tt.dial})
			if err != nil {
				t.Fatal(err)
			}
			if got := c.Check(context.Background()); got.OK != tt.wantOK {
				t.Fatalf("Check() = %+v, want OK=%v", got, tt.wantOK)
			}
		})
	}
}

func TestNewTCPValidates(t *testing.T) {
	if _, err := NewTCP(TCPConfig{Addr: "no-port", Timeout: time.Second}); err == nil {
		t.Error("expected error for a target without a port")
	}
	if _, err := NewTCP(TCPConfig{Addr: "db:5432"}); err == nil {
		t.Error("expected error for a zero timeout")
	}
}
