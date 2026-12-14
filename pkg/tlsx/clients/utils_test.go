package clients

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/projectdiscovery/fastdialer/fastdialer"
)

// GetConn used to write the 5 second default into the shared Options, which
// every worker reads. With the race detector on, two concurrent calls would
// trip on it; without it, the timeout silently changed for the whole run.
func TestGetConnDoesNotMutateSharedOptions(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())

	dialer, err := fastdialer.NewDialer(fastdialer.DefaultOptions)
	if err != nil {
		t.Fatalf("dialer: %v", err)
	}
	opts := &Options{Fastdialer: dialer}
	conn, err := GetConn(context.Background(), "127.0.0.1", "127.0.0.1", port, opts)
	if err != nil {
		t.Fatalf("GetConn: %v", err)
	}
	conn.Close()

	if opts.Timeout != 0 {
		t.Errorf("GetConn wrote Timeout=%d into the shared Options", opts.Timeout)
	}
}

func TestGetConnAppliesDeadline(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())

	dialer, err := fastdialer.NewDialer(fastdialer.DefaultOptions)
	if err != nil {
		t.Fatalf("dialer: %v", err)
	}
	conn, err := GetConn(context.Background(), "127.0.0.1", "127.0.0.1", port, &Options{Fastdialer: dialer, Timeout: 3})
	if err != nil {
		t.Fatalf("GetConn: %v", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatalf("conn is not usable: %v", err)
	}
}
