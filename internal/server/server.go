package server

import (
	"errors"
	"fmt"
	"io"
	logger "log"
	"net"
	"sync"

	"github.com/rettenwander/loghub/log"
)

type Server struct {
	option *Option

	publisher Publisher

	listener net.Listener
	quit     chan any
	wg       sync.WaitGroup
	mu       sync.Mutex
	conns    map[net.Conn]struct{}
}

func New(opts ...OptionFunc) *Server {
	option := defaultOptions()

	for _, opt := range opts {
		opt(option)
	}

	return &Server{
		option:    option,
		publisher: option.publisher,
		quit:      make(chan any),
		conns:     make(map[net.Conn]struct{}),
	}
}

func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.option.port)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	s.listener = l

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return nil
			default:
				logger.Printf("Failed to Accept conn: %v", err)
			}
		}

		s.wg.Go(func() {
			s.handle(conn)
		})
	}
}

func (s *Server) Stop() error {
	close(s.quit)
	err := s.listener.Close()
	if err != nil {
		return err
	}

	s.mu.Lock()
	for conn := range s.conns {
		conn.Close()
	}
	s.mu.Unlock()

	s.wg.Wait()
	return nil
}

func (s *Server) handle(conn net.Conn) {
	s.mu.Lock()
	s.conns[conn] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
		conn.Close()
	}()

	parser := log.NewParser(conn)

	init, err := parser.Next()
	if err != nil || init.Type != "HELLO" {
		conn.Write([]byte("NOK\n"))
		conn.Close()
		return
	}

	parser.ServiceName(init.Msg)
	conn.Write([]byte("OK\n"))

	for {
		log, err := parser.Next()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				if errors.Is(err, io.EOF) {
					return
				}
				continue
			}
		}

		if s.publisher != nil {
			s.publisher.Publish(log)
		}
	}
}
