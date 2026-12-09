package check

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bonkey-watchdog/internal/policy"
)

func TestDisk(t *testing.T) {
	tests := []struct {
		name   string
		used   float64
		err    error
		max    float64
		wantOK bool
	}{
		{"under threshold", 40, nil, 90, true},
		{"at threshold", 90, nil, 90, true},
		{"over threshold", 95, nil, 90, false},
		{"statfs error", 0, errors.New("boom"), 90, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := NewDisk(DiskConfig{
				Path:           "/data",
				MaxUsedPercent: tt.max,
				Usage:          func(string) (float64, error) { return tt.used, tt.err },
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := d.Check(context.Background()); got.OK != tt.wantOK {
				t.Fatalf("Check() = %+v, want OK=%v", got, tt.wantOK)
			}
		})
	}
}

func TestHTTP(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		delay   time.Duration
		timeout time.Duration
		wantOK  bool
	}{
		{"200 passes", http.StatusOK, 0, time.Second, true},
		{"503 fails", http.StatusServiceUnavailable, 0, time.Second, false},
		{"slow upstream times out", http.StatusOK, 200 * time.Millisecond, 20 * time.Millisecond, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-time.After(tt.delay):
				case <-r.Context().Done():
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			h, err := NewHTTP(HTTPConfig{URL: srv.URL, Timeout: tt.timeout})
			if err != nil {
				t.Fatal(err)
			}
			if got := h.Check(context.Background()); got.OK != tt.wantOK {
				t.Fatalf("Check() = %+v, want OK=%v", got, tt.wantOK)
			}
		})
	}
}

func TestRegistryRejectsUnknownType(t *testing.T) {
	_, err := DefaultRegistry().Build(policy.CheckSpec{Name: "x", Type: "carrier-pigeon"})
	if err == nil {
		t.Fatal("expected an error for an unknown check type")
	}
}
