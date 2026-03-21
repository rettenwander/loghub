package client

import (
	"bufio"
	"errors"
	"fmt"
	"net"

	"github.com/rettenwander/loghub/log"
)

var ErrConnectionNotReady = errors.New("Connection not ready")

type Client struct {
	name string

	ready bool
	conn  net.Conn
}

func New(name string) *Client {
	return &Client{
		name: name,
	}
}

func (c *Client) Open(addr string) error {
	if c.conn != nil {
		return fmt.Errorf("Client already connected")
	}

	var err error
	c.conn, err = net.Dial("tcp", addr)
	if err != nil {
		return err
	}

	return c.init()
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}

	c.ready = false
	return c.conn.Close()
}

func (c *Client) Info(msg string) error {
	return c.write(log.Info, msg)
}

func (c *Client) Error(msg string) error {
	return c.write(log.Error, msg)
}

func (c *Client) Warn(msg string) error {
	return c.write(log.Warn, msg)
}

func (c *Client) Debug(msg string) error {
	return c.write(log.Debug, msg)
}

func (c *Client) init() error {
	_, err := fmt.Fprintf(c.conn, "%s %s\n", "HELLO", c.name)
	if err != nil {
		return err
	}

	r := bufio.NewReader(c.conn)
	ack, err := r.ReadString('\n')
	if err != nil {
		return err
	}

	if ack != "OK\n" {
		return fmt.Errorf("Failed to establish connection")
	}

	c.ready = true
	return nil
}

func (c *Client) write(t log.LogType, m string) error {
	if c.conn == nil || !c.ready {
		return ErrConnectionNotReady
	}

	_, err := fmt.Fprintf(c.conn, "%s %s\n", t, m)
	return err
}
