package commands

import (
	"go-redis/store"
	"net"
)

type PingMessage struct{}

func NewPingMessage() *PingMessage {
	return &PingMessage{}
}
func (m *PingMessage) ToBytes() []byte {
	return []byte("+PING\r\n")
}
func (m *PingMessage) Handle(conn net.Conn, store *store.Store) error {
	_, err := conn.Write([]byte("+PONG\r\n"))
	if err != nil {
		return err
	}
	return nil
}
