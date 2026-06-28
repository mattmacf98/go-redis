package main

import (
	"bufio"
	"fmt"
	"go-redis/commands"
	"go-redis/parser"
	"go-redis/store"
	"log"
	"net"
	"strings"
)

func main() {
	store := store.NewStore()
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalf("Failed to bind to port 6379: %v", err)
	}
	defer listener.Close()

	fmt.Println("mini-redis server listening on :6379")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			return
		}
		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *store.Store) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		value, err := parser.ReadValue(reader)
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}
		tokens := extractTokens(value, conn)
		dispatchCommand(tokens, conn, store)
	}
}

func extractTokens(value parser.Value, conn net.Conn) []string {
	var tokens []string
	switch value.Type {
	case parser.TypeSimpleString:
		tokens = append(tokens, value.Str)
	case parser.TypeArray:
		for _, v := range value.Array {
			tokens = append(tokens, extractTokens(v, conn)...)
		}
	case parser.TypeBulkString:
		tokens = append(tokens, value.Str)
	default:
		panic(fmt.Sprintf("value type is unknown: %c", value.Type))
	}

	return tokens
}

func dispatchCommand(tokens []string, conn net.Conn, store *store.Store) {
	command := strings.ToUpper(tokens[0])
	switch command {
	case "PING":
		pingMessage := commands.NewPingMessage()
		pingMessage.Handle(conn, store)
	case "ECHO":
		echoMessage := commands.NewEchoMessage(tokens[1:])
		echoMessage.Handle(conn, store)
	case "SET":
		setMessage := commands.NewSetMessage(tokens[1:])
		setMessage.Handle(conn, store)
	case "GET":
		getMessage := commands.NewGetMessage(tokens[1:])
		getMessage.Handle(conn, store)
	case "DELETE":
		deleteMessage := commands.NewDeleteMessage(tokens[1:])
		deleteMessage.Handle(conn, store)
	}
}
