package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type ExistsMessage struct {
	Key string
}

func NewExistsMessage(tokens []string) *ExistsMessage {
	return &ExistsMessage{Key: tokens[0]}
}

func (m *ExistsMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n")
}

func (m *ExistsMessage) Handle(conn net.Conn, store *store.Store) error {
	value, err := store.Get(m.Key)

	if err != nil || value == nil {
		integerMessage := NewIntegerMessage(0)
		integerMessage.Handle(conn, store)
		return nil
	}
	integerMessage := NewIntegerMessage(1)
	integerMessage.Handle(conn, store)
	return nil
}
