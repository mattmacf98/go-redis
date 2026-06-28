package main

import (
	"fmt"
	"go-redis/store"
	"net"
	"time"
)

func Run(addr string) error {
	s := store.NewStore()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer listener.Close()

	fmt.Printf("mini-redis server listening on %s\n", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept: %w", err)
		}
		go handleConnection(conn, s)
	}
}

func startServer(addr string) (func(), error) {
	s := store.NewStore()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleConnection(conn, s)
		}
	}()

	return func() {
		listener.Close()
		<-done
	}, nil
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
