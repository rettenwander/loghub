package server_test

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/rettenwander/loghub/internal/server"
	"github.com/rettenwander/loghub/log"
)

type mockPublisher struct {
	ch chan log.Log
}

func newMockPublisher() *mockPublisher {
	return &mockPublisher{ch: make(chan log.Log, 8)}
}

func (m *mockPublisher) Publish(l log.Log) {
	m.ch <- l
}

func (m *mockPublisher) receive(t *testing.T) log.Log {
	t.Helper()
	select {
	case l := <-m.ch:
		return l
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for log")
		return log.Log{}
	}
}

func startServer(t *testing.T, port int) *mockPublisher {
	t.Helper()

	pub := newMockPublisher()
	srv := server.New(server.WihtPort(port), server.WihtPublisher(pub))

	go srv.Run()
	t.Cleanup(func() { srv.Stop() })

	time.Sleep(10 * time.Millisecond)
	return pub
}

func dial(t *testing.T, port int) (net.Conn, *bufio.Reader) {
	t.Helper()

	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { conn.Close() })

	return conn, bufio.NewReader(conn)
}

func handshake(t *testing.T, conn net.Conn, r *bufio.Reader, service string) {
	t.Helper()

	fmt.Fprintf(conn, "HELLO %s\n", service)
	resp, _ := r.ReadString('\n')
	if resp != "OK\n" {
		t.Fatalf("expected OK, got %q", resp)
	}
}

func TestHandshakeOK(t *testing.T) {
	startServer(t, 14242)
	conn, r := dial(t, 14242)
	handshake(t, conn, r, "myservice")
}

func TestHandshakeNOK(t *testing.T) {
	startServer(t, 14243)
	conn, r := dial(t, 14243)

	fmt.Fprintf(conn, "HELL myservice\n")
	resp, _ := r.ReadString('\n')
	if resp != "NOK\n" {
		t.Fatalf("expected NOK, got %q", resp)
	}
}

func TestHandshakePublish(t *testing.T) {
	pub := startServer(t, 14244)
	conn, r := dial(t, 14244)
	handshake(t, conn, r, "myservice")

	fmt.Fprintf(conn, "INFO test\n")
	l := pub.receive(t)
	if l.Msg != "test" || l.Type != log.Info || l.Service != "myservice" {
		t.Errorf("unexpected log: %+v", l)
	}

	fmt.Fprintf(conn, "ERROR err\n")
	l = pub.receive(t)
	if l.Msg != "err" || l.Type != log.Error {
		t.Errorf("unexpected log: %+v", l)
	}
}
