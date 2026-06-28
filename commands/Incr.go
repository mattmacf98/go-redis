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
	value, err := store.Get(m.Key)
	if err != nil || value == nil {
		store.Set(m.Key, "1", -1)
		integerMessage := NewIntegerMessage(1)
		integerMessage.Handle(conn, store)
		return nil
	}

	currentValue, err := strconv.Atoi(value.Value)
	if err != nil {
		return err
	}
	newValue := currentValue + 1
	store.Set(m.Key, strconv.Itoa(newValue), -1)
	integerMessage := NewIntegerMessage(newValue)
	integerMessage.Handle(conn, store)
	return nil
}
