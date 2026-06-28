package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type GetMessage struct {
	Key string
}

func NewGetMessage(tokens []string) *GetMessage {
	return &GetMessage{Key: tokens[0]}
}
func (m *GetMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n")
}

func (m *GetMessage) Handle(conn net.Conn, store *store.Store) error {
	value, err := store.Get(m.Key)
	if err != nil {
		nullBulkStringMessage := NewBulkStringMessage(nil)
		nullBulkStringMessage.Handle(conn, store)
		return nil
	}
	if value == nil {
		nullBulkStringMessage := NewBulkStringMessage(nil)
		nullBulkStringMessage.Handle(conn, store)
	} else {
		bulkStringMessage := NewBulkStringMessage(&value.Value)
		bulkStringMessage.Handle(conn, store)
	}
	return nil
}
