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
	value, err := store.Get(m.Key)
	if err != nil || value == nil {
		store.Set(m.Key, "-1", -1)
		integerMessage := NewIntegerMessage(-1)
		integerMessage.Handle(conn, store)
		return nil
	}

	currentValue, err := strconv.Atoi(value.Value)
	if err != nil {
		return err
	}
	newValue := currentValue - 1
	store.Set(m.Key, strconv.Itoa(newValue), -1)
	integerMessage := NewIntegerMessage(newValue)
	integerMessage.Handle(conn, store)
	return nil
}
