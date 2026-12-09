// Command harness simulates the node's neighbours for Exercise 15.
// DO NOT EDIT — it is part of the test rig, not the watchdog.
//
//	:9180  "telephone" sidecar   GET /health -> 200, or 503 when told to fail
//	:9181  "upstream-db"         plain TCP listener (accepts and closes)
//	:9182  "blackhole"           accept queue kept full, so new connections
//	                             hang in SYN — like a firewalled upstream
//
// verify.sh flips their state through admin routes on :9180:
//
//	POST /admin/telephone/{up|down}
//	POST /admin/tcp/{up|down}
package main

import (
	"log"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	httpAddr      = "127.0.0.1:9180"
	tcpAddr       = "127.0.0.1:9181"
	blackholePort = 9182
)

// startBlackhole listens with a zero backlog, never accepts, and fills the
// accept queue itself, so the kernel silently drops further connection
// attempts and a dialer without a timeout waits indefinitely.
func startBlackhole() ([]net.Conn, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, err
	}
	_ = syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	sa := &syscall.SockaddrInet4{Port: blackholePort, Addr: [4]byte{127, 0, 0, 1}}
	if err := syscall.Bind(fd, sa); err != nil {
		return nil, err
	}
	if err := syscall.Listen(fd, 0); err != nil {
		return nil, err
	}
	var held []net.Conn
	for i := 0; i < 16; i++ {
		c, err := net.DialTimeout("tcp", "127.0.0.1:9182", 200*time.Millisecond)
		if err != nil {
			break // queue is full: further SYNs are now dropped
		}
		held = append(held, c)
	}
	return held, nil
}

type tcpUpstream struct {
	mu sync.Mutex
	ln net.Listener
}

func (u *tcpUpstream) up() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.ln != nil {
		return nil
	}
	ln, err := net.Listen("tcp", tcpAddr)
	if err != nil {
		return err
	}
	u.ln = ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	return nil
}

func (u *tcpUpstream) down() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.ln != nil {
		_ = u.ln.Close()
		u.ln = nil
	}
}

func main() {
	var telephoneDown atomic.Bool
	upstream := &tcpUpstream{}
	if err := upstream.up(); err != nil {
		log.Fatal(err)
	}
	held, err := startBlackhole()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		for _, c := range held {
			_ = c.Close()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		if telephoneDown.Load() {
			http.Error(w, "telephone: no dial tone", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /admin/telephone/{state}", func(w http.ResponseWriter, r *http.Request) {
		telephoneDown.Store(r.PathValue("state") == "down")
		_, _ = w.Write([]byte("telephone " + r.PathValue("state") + "\n"))
	})
	mux.HandleFunc("POST /admin/tcp/{state}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("state") == "down" {
			upstream.down()
		} else if err := upstream.up(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("tcp " + r.PathValue("state") + "\n"))
	})

	log.Printf("harness: telephone on %s, upstream-db on %s, blackhole on :%d", httpAddr, tcpAddr, blackholePort)
	log.Fatal(http.ListenAndServe(httpAddr, mux))
}
