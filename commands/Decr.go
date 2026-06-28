package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type DecrMessage struct {
	Key string
}

func NewDecrMessage(tokens []string) *DecrMessage {
	return &DecrMessage{Key: tokens[0]}
}

func (m *DecrMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n")
}

func (m *DecrMessage) Handle(conn net.Conn, store *store.Store) error {
	newValue, err := store.Decr(m.Key)
	if err != nil {
		return err
	}
	integerMessage := NewIntegerMessage(newValue)
	integerMessage.Handle(conn, store)
	return nil
}
