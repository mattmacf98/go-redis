package commands

import (
	"net"
)

type RespMessage interface {
	ToBytes() []byte
	Handle(conn net.Conn) error
}
