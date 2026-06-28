package commands

import (
	"go-redis/store"
	"net"
)

type RespMessage interface {
	ToBytes() []byte
	Handle(conn net.Conn, store *store.Store) error
}
