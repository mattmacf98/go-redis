package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type IncrMessage struct {
	Key string
}

func NewIncrMessage(tokens []string) *IncrMessage {
	return &IncrMessage{Key: tokens[0]}
}

func (m *IncrMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n")
}

func (m *IncrMessage) Handle(conn net.Conn, store *store.Store) error {
	newValue, err := store.Incr(m.Key)
	if err != nil {
		return err
	}
	integerMessage := NewIntegerMessage(newValue)
	integerMessage.Handle(conn, store)
	return nil
}
