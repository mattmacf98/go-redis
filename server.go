package main

import (
	"bufio"
	"fmt"
	"go-redis/parser"
	"go-redis/store"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

type commandEvent struct {
	conn   net.Conn
	tokens []string
}

type eventServer struct {
	listener net.Listener
	store    *store.Store
	events   chan commandEvent
	stopCh   chan struct{}
	stopped  chan struct{}

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	once  sync.Once
}

func Run(addr string) error {
	server, err := startEventServer(addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer server.stop()
	fmt.Printf("mini-redis server listening on %s\n", addr)

	<-server.stopped
	return nil
}

func startServer(addr string) (func(), error) {
	server, err := startEventServer(addr)
	if err != nil {
		return nil, err
	}

	return func() {
		server.stop()
		<-server.stopped
	}, nil
}

func startEventServer(addr string) (*eventServer, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	server := &eventServer{
		listener: listener,
		store:    store.NewStore(),
		events:   make(chan commandEvent, 1024),
		stopCh:   make(chan struct{}),
		stopped:  make(chan struct{}),
		conns:    make(map[net.Conn]struct{}),
	}

	go server.acceptLoop()
	go server.eventLoop()

	return server, nil
}

func (s *eventServer) acceptLoop() {
	defer close(s.stopped)

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.trackConn(conn)
		go s.readConnection(conn)
	}
}

func (s *eventServer) eventLoop() {
	for {
		select {
		case event := <-s.events:
			dispatchCommand(event.tokens, event.conn, s.store)
		case <-s.stopCh:
			return
		}
	}
}

func (s *eventServer) readConnection(conn net.Conn) {
	defer func() {
		s.untrackConn(conn)
		conn.Close()
	}()

	reader := bufio.NewReader(conn)
	for {
		value, err := parser.ReadValue(reader)
		if err != nil {
			if err != io.EOF && err != io.ErrUnexpectedEOF {
				log.Printf("Read error: %v", err)
			}
			return
		}

		select {
		case s.events <- commandEvent{conn: conn, tokens: extractTokens(value, conn)}:
		case <-s.stopCh:
			return
		}
	}
}

func (s *eventServer) trackConn(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conns[conn] = struct{}{}
}

func (s *eventServer) untrackConn(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns, conn)
}

func (s *eventServer) stop() {
	s.once.Do(func() {
		close(s.stopCh)
		s.listener.Close()

		s.mu.Lock()
		defer s.mu.Unlock()
		for conn := range s.conns {
			conn.Close()
		}
	})
}

func waitForServer(addr string) error {
	for range 50 {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("server not ready at %s", addr)
}
