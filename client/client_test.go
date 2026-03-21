package client_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/rettenwander/loghub/client"
	"github.com/rettenwander/loghub/log"
)

func TestOpenHandshakeNOK(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ln.Close()
	})

	ch := make(chan *bufio.Reader, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		r := bufio.NewReader(conn)
		r.ReadString('\n')
		fmt.Fprint(conn, "NOK\n")
		ch <- r
	}()

	c := client.New("mysvc")
	err = c.Open(ln.Addr().String())
	if err == nil {
		t.Fatal("Expected error")
	}
}

func TestOpenHandshakeOK(t *testing.T) {
	ln, _ := newTestServer(t)

	c := client.New("mysvc")
	if err := c.Open(ln.Addr().String()); err != nil {
		t.Fatalf("Open: %v", err)
	}

	defer c.Close()
}

func TestWriteBeforeOpen(t *testing.T) {
	c := client.New("mysvc")

	type logFn = func(string) error
	table := [...]logFn{
		c.Info,
		c.Debug,
		c.Error,
		c.Warn,
	}

	for _, fn := range table {
		err := fn("Test")
		if err == nil {
			t.Fatal("Expected error")
		} else if !errors.Is(err, client.ErrConnectionNotReady) {
			t.Fatalf("Expected error to be \"%s\": got \"%s\"", client.ErrConnectionNotReady, err)
		}
	}
}

func TestWriteAfterClose(t *testing.T) {
	ln, _ := newTestServer(t)
	c := newTestClient(t, ln.Addr().String())
	c.Close()

	type logFn = func(string) error
	table := [...]logFn{
		c.Info,
		c.Debug,
		c.Error,
		c.Warn,
	}

	for _, fn := range table {
		err := fn("Test")
		if err == nil {
			t.Fatal("Expected error")
		} else if !errors.Is(err, client.ErrConnectionNotReady) {
			t.Fatalf("Expected error to be \"%s\": got \"%s\"", client.ErrConnectionNotReady, err)
		}
	}
}

func TestAllLogLevels(t *testing.T) {
	ln, ch := newTestServer(t)
	c := newTestClient(t, ln.Addr().String())

	type logFn = func(string) error
	table := [...]struct {
		fn logFn
		t  log.LogType
	}{
		{
			fn: c.Info,
			t:  log.Info,
		},
		{
			fn: c.Debug,
			t:  log.Debug,
		},
		{
			fn: c.Error,
			t:  log.Error,
		},
		{
			fn: c.Warn,
			t:  log.Warn,
		},
	}

	for _, test := range table {
		if err := test.fn("Test"); err != nil {
			t.Fatalf("%s: %v", test.t, err)
		}
	}

	var r *bufio.Reader
	select {
	case r = <-ch:
	case <-time.After(time.Second):
		t.Fatal("timed out")
	}

	for _, test := range table {
		line, _ := r.ReadString('\n')
		if !strings.HasPrefix(line, test.t) {
			t.Errorf("Wrong log type: got %q, want %q", strings.Split(line, " ")[0], test.t)
		}

		if !strings.HasSuffix(line, "Test\n") {
			t.Errorf("Wrong log message: got %q, want suffix %q", line, "Test\n")
		}
	}
}

func newTestClient(t *testing.T, addr string) *client.Client {
	t.Helper()

	c := client.New("mysvc")
	if err := c.Open(addr); err != nil {
		t.Fatalf("Open: %v", err)
	}

	t.Cleanup(func() {
		c.Close()
	})

	return c
}

func newTestServer(t *testing.T) (net.Listener, chan *bufio.Reader) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ln.Close()
	})

	ch := make(chan *bufio.Reader, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		r := bufio.NewReader(conn)
		r.ReadString('\n')
		fmt.Fprint(conn, "OK\n")
		ch <- r
	}()

	return ln, ch
}
