package commands

import (
	"net"
	"strconv"
)

type EchoMessage struct {
	Message string
}

func NewEchoMessage(message string) *EchoMessage {
	return &EchoMessage{
		Message: message,
	}
}
func (m *EchoMessage) ToBytes() []byte {
	return []byte("$" + strconv.Itoa(len(m.Message)) + "\r\n" + m.Message + "\r\n")
}

func (m *EchoMessage) Handle(conn net.Conn) error {
	_, err := conn.Write(m.ToBytes())
	if err != nil {
		return err
	}
	return nil
}
