package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type IntegerMessage struct {
	Value int
}

func NewIntegerMessage(value int) *IntegerMessage {
	return &IntegerMessage{Value: value}
}

func (m *IntegerMessage) ToBytes() []byte {
	return []byte(":" + strconv.Itoa(m.Value) + "\r\n")
}

func (m *IntegerMessage) Handle(conn net.Conn, store *store.Store) error {
	_, err := conn.Write(m.ToBytes())
	if err != nil {
		return err
	}
	return nil
}
