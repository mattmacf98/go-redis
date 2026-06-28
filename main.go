package main

import (
	"bufio"
	"fmt"
	"go-redis/commands"
	"go-redis/parser"
	"log"
	"net"
	"strings"
)

func main() {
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
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		value, err := parser.ReadValue(reader)
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}
		tokens := extractTokens(value, conn)
		dispatchCommand(tokens, conn)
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

func dispatchCommand(tokens []string, conn net.Conn) {
	command := strings.ToUpper(tokens[0])
	switch command {
	case "PING":
		pingMessage := commands.NewPingMessage()
		pingMessage.Handle(conn)
	case "ECHO":
		echoMessage := commands.NewEchoMessage(tokens[1])
		echoMessage.Handle(conn)
	}
}
