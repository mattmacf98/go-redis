package commands

import (
	"go-redis/store"
	"net"
	"strconv"
)

type DeleteMessage struct {
	Key string
}

func NewDeleteMessage(tokens []string) *DeleteMessage {
	return &DeleteMessage{Key: tokens[0]}
}
func (m *DeleteMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n")
}
func (m *DeleteMessage) Handle(conn net.Conn, store *store.Store) error {
	n := store.Delete(m.Key)
	_, err := conn.Write([]byte(":" + strconv.Itoa(n) + "\r\n"))
	if err != nil {
		return err
	}
	return nil
}
