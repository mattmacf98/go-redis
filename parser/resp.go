package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// Each RESP2 type is identified by its first byte
const (
	TypeSimpleString = '+'
	TypeError        = '-'
	TypeInteger      = ':'
	TypeBulkString   = '$'
	TypeArray        = '*'
)

// Value holds a parsed RESP2 message
type Value struct {
	Type    byte
	Str     string
	Integer int64
	Array   []Value
	IsNull  bool
}

// ReadValue reads one RESP2 value from the stream
func ReadValue(reader *bufio.Reader) (Value, error) {
	typeByte, err := reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch typeByte {
	case TypeSimpleString, TypeError:
		return readSimple(reader, typeByte)
	case TypeInteger:
		return readInteger(reader)
	case TypeBulkString:
		return readBulkString(reader)
	case TypeArray:
		return readArray(reader)
	default:
		return Value{}, fmt.Errorf("unknown RESP type: %c", typeByte)
	}
}

// readSimple handles + (simple string) and - (error) types
func readSimple(reader *bufio.Reader, typeByte byte) (Value, error) {
	line, err := readLine(reader)
	if err != nil {
		return Value{}, err
	}
	return Value{Type: typeByte, Str: line}, nil
}

// readInteger parses a : integer line
func readInteger(reader *bufio.Reader) (Value, error) {
	line, err := readLine(reader)
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Value{}, err
	}
	return Value{Type: TypeInteger, Integer: n}, nil
}

// readLine reads until \n and strips the trailing \r\n
func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 2 {
		return "", fmt.Errorf("invalid RESP line")
	}
	return line[:len(line)-2], nil // strip \r\n
}

func readBulkString(reader *bufio.Reader) (Value, error) {
	line, err := readLine(reader)
	if err != nil {
		return Value{}, err
	}
	length, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, err
	}
	if length == -1 {
		return Value{Type: TypeBulkString, IsNull: true}, nil
	}

	buf := make([]byte, length+2) // +2 for \r\n
	_, err = io.ReadFull(reader, buf)
	if err != nil {
		return Value{}, err
	}
	return Value{Type: TypeBulkString, Str: string(buf[:length])}, nil
}

func readArray(reader *bufio.Reader) (Value, error) {
	line, err := readLine(reader)
	if err != nil {
		return Value{}, err
	}
	count, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, err
	}
	if count == -1 {
		return Value{Type: TypeArray, IsNull: true}, nil
	}

	values := make([]Value, count)
	for i := 0; i < count; i++ {
		val, err := ReadValue(reader)
		if err != nil {
			return Value{}, err
		}
		values[i] = val
	}
	return Value{Type: TypeArray, Array: values}, nil
}
