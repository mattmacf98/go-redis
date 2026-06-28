package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type BulkStringMessage struct {
	Value *string
}

func NewBulkStringMessage(value *string) *BulkStringMessage {
	return &BulkStringMessage{Value: value}
}
func (m *BulkStringMessage) ToBytes() []byte {
	if m.Value == nil {
		return []byte("$-1\r\n")
	}
	return []byte("$" + strconv.Itoa(len(*m.Value)) + "\r\n" + *m.Value + "\r\n")
}
func (m *BulkStringMessage) Handle(conn net.Conn, store *store.Store) error {
	_, err := conn.Write(m.ToBytes())
	if err != nil {
		return err
	}
	return nil
}
