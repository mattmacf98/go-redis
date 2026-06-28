# Build a Redis Clone in Go

In this tutorial you will build a working Redis-compatible server from scratch using Go's standard library. By the end you will have a TCP server that speaks the Redis Serialization Protocol (RESP) and supports PING, ECHO, GET, SET, DEL, INCR, DECR, and EXISTS.

---

## Step 1 — TCP listener that always responds with PONG

Start with the simplest possible server: open a TCP socket, accept connections in a loop, and write `+PONG\r\n` for every byte that arrives.

**`main.go`**
```go
package main

import "log"

func main() {
    if err := Run(":6379"); err != nil {
        log.Fatal(err)
    }
}
```

**`server.go`**
```go
package main

import (
    "fmt"
    "net"
)

func Run(addr string) error {
    listener, err := net.Listen("tcp", addr)
    if err != nil {
        return fmt.Errorf("listen on %s: %w", addr, err)
    }
    defer listener.Close()

    fmt.Printf("mini-redis listening on %s\n", addr)

    for {
        conn, err := listener.Accept()
        if err != nil {
            return fmt.Errorf("accept: %w", err)
        }
        go handleConnection(conn)
    }
}

func handleConnection(conn net.Conn) {
    defer conn.Close()
    buf := make([]byte, 1024)
    for {
        _, err := conn.Read(buf)
        if err != nil {
            return
        }
        conn.Write([]byte("+PONG\r\n"))
    }
}
```

Test it by running `go run .` and then in a separate terminal:
```
redis-cli PING
# → PONG
```

---

## Step 2 — Command struct and interface

Instead of writing raw bytes everywhere, introduce a `RespMessage` interface so each command knows how to serialize itself and how to handle a connection.

**`commands/RespMessage.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
)

type RespMessage interface {
    ToBytes() []byte
    Handle(conn net.Conn, store *store.Store) error
}
```

Then create the PING command as the first concrete implementation:

**`commands/Ping.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
)

type PingMessage struct{}

func NewPingMessage() *PingMessage {
    return &PingMessage{}
}

func (m *PingMessage) ToBytes() []byte {
    return []byte("+PING\r\n")
}

func (m *PingMessage) Handle(conn net.Conn, store *store.Store) error {
    _, err := conn.Write([]byte("+PONG\r\n"))
    return err
}
```

The `+` prefix is RESP notation for a simple string. Every response your server sends will follow RESP format.

Two reusable response types — a bulk string and an integer — are worth extracting now because nearly every command needs one of them:

**`commands/BulkString.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
    "strconv"
)

type BulkStringMessage struct {
    Value *string // nil → null bulk string ($-1\r\n)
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
    return err
}
```

**`commands/IntegerMessage.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
    "strconv"
)

type IntegerMessage struct {
    Value int
}

func NewIntegerMessage(value int) *IntegerMessage {
    return &IntegerMessage{Value: value}
}

func (m *IntegerMessage) ToBytes() []byte {
    return []byte(":" + strconv.Itoa(m.Value) + "\r\n")
}

func (m *IntegerMessage) Handle(conn net.Conn, store *store.Store) error {
    _, err := conn.Write(m.ToBytes())
    return err
}
```

---

## Step 3 — RESP parsing

Real Redis clients don't send plain text — they send RESP-encoded arrays. For example, `SET foo bar` arrives over the wire as:

```
*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n
```

RESP has five types, each identified by its first byte:

| Byte | Type          | Example              |
|------|---------------|----------------------|
| `+`  | Simple string | `+OK\r\n`            |
| `-`  | Error         | `-ERR message\r\n`   |
| `:`  | Integer       | `:42\r\n`            |
| `$`  | Bulk string   | `$5\r\nhello\r\n`    |
| `*`  | Array         | `*2\r\n$3\r\nfoo...` |

**`parser/resp.go`**
```go
package parser

import (
    "bufio"
    "fmt"
    "io"
    "strconv"
)

const (
    TypeSimpleString = '+'
    TypeError        = '-'
    TypeInteger      = ':'
    TypeBulkString   = '$'
    TypeArray        = '*'
)

type Value struct {
    Type    byte
    Str     string
    Integer int64
    Array   []Value
    IsNull  bool
}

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

func readSimple(reader *bufio.Reader, typeByte byte) (Value, error) {
    line, err := readLine(reader)
    if err != nil {
        return Value{}, err
    }
    return Value{Type: typeByte, Str: line}, nil
}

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
```

The key insight is that `ReadValue` is recursive — `readArray` calls `ReadValue` for each element, so nested structures work for free.

---

## Step 4 — Token extraction, command dispatching, and ECHO

Now wire up the parser. The `handleConnection` loop reads one RESP value per iteration, flattens it into a `[]string` of tokens, and dispatches on the first token (the command name).

**`handlers.go`**
```go
package main

import (
    "bufio"
    "fmt"
    "go-redis/commands"
    "go-redis/parser"
    "go-redis/store"
    "io"
    "log"
    "net"
    "strings"
)

func handleConnection(conn net.Conn, store *store.Store) {
    defer conn.Close()
    reader := bufio.NewReader(conn)

    for {
        value, err := parser.ReadValue(reader)
        if err != nil {
            if err != io.EOF && err != io.ErrUnexpectedEOF {
                log.Printf("read error: %v", err)
            }
            return
        }
        tokens := extractTokens(value, conn)
        dispatchCommand(tokens, conn, store)
    }
}

func extractTokens(value parser.Value, conn net.Conn) []string {
    var tokens []string
    switch value.Type {
    case parser.TypeSimpleString:
        tokens = append(tokens, value.Str)
    case parser.TypeArray:
        for _, v := range value.Array {
            tokens = append(tokens, extractTokens(v, conn)...)
        }
    case parser.TypeBulkString:
        tokens = append(tokens, value.Str)
    default:
        panic(fmt.Sprintf("unknown value type: %c", value.Type))
    }
    return tokens
}

func dispatchCommand(tokens []string, conn net.Conn, store *store.Store) {
    command := strings.ToUpper(tokens[0])
    switch command {
    case "PING":
        commands.NewPingMessage().Handle(conn, store)
    case "ECHO":
        commands.NewEchoMessage(tokens[1:]).Handle(conn, store)
    }
}
```

And the ECHO command:

**`commands/Echo.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
    "strconv"
)

type EchoMessage struct {
    Message string
}

func NewEchoMessage(tokens []string) *EchoMessage {
    return &EchoMessage{Message: tokens[0]}
}

func (m *EchoMessage) ToBytes() []byte {
    return []byte("$" + strconv.Itoa(len(m.Message)) + "\r\n" + m.Message + "\r\n")
}

func (m *EchoMessage) Handle(conn net.Conn, store *store.Store) error {
    _, err := conn.Write(m.ToBytes())
    return err
}
```

Test:
```
redis-cli ECHO "hello world"
# → "hello world"
```

---

## Step 5 — GET, SET, DEL and the store

Commands need shared state. Introduce a `Store` backed by a mutex-protected map. The store also handles TTL expiry — a key is lazily deleted the first time it is read after its expiry time.

**`store/store.go`**
```go
package store

import (
    "fmt"
    "sync"
    "time"
)

type StoreEntry struct {
    Value        string
    ExpireTimeMS int64
}

type Store struct {
    Data  map[string]StoreEntry
    Mutex sync.Mutex
}

func NewStore() *Store {
    return &Store{Data: make(map[string]StoreEntry)}
}

func (d *Store) Set(key string, value string, expireTimeMS int64) {
    d.Mutex.Lock()
    defer d.Mutex.Unlock()

    if expireTimeMS > 0 {
        expireTimeMS = time.Now().UnixMilli() + expireTimeMS
    } else {
        expireTimeMS = -1
    }
    d.Data[key] = StoreEntry{Value: value, ExpireTimeMS: expireTimeMS}
}

func (d *Store) Get(key string) (*StoreEntry, error) {
    d.Mutex.Lock()
    defer d.Mutex.Unlock()

    value, ok := d.Data[key]
    if !ok {
        return nil, fmt.Errorf("key not found")
    }
    if value.ExpireTimeMS > 0 && time.Now().UnixMilli() > value.ExpireTimeMS {
        delete(d.Data, key)
        return nil, nil // expired
    }
    return &value, nil
}

func (d *Store) Delete(key string) int {
    d.Mutex.Lock()
    defer d.Mutex.Unlock()

    if _, ok := d.Data[key]; !ok {
        return 0
    }
    delete(d.Data, key)
    return 1
}
```

Update `Run` and `startServer` in `server.go` to create a store and pass it to `handleConnection`.

Now add the three commands. Note how SET supports an optional `PX` argument for millisecond TTL:

**`commands/Set.go`**
```go
package commands

import (
    "go-redis/store"
    "net"
    "strconv"
)

type SetMessage struct {
    Key          string
    Value        string
    ExpireTimeMS int64
}

func NewSetMessage(tokens []string) *SetMessage {
    key, value := tokens[0], tokens[1]
    if len(tokens) < 3 || tokens[2] != "PX" {
        return &SetMessage{Key: key, Value: value, ExpireTimeMS: -1}
    }
    expireTimeMS, err := strconv.ParseInt(tokens[3], 10, 64)
    if err != nil {
        panic(err)
    }
    return &SetMessage{Key: key, Value: value, ExpireTimeMS: expireTimeMS}
}

func (m *SetMessage) ToBytes() []byte {
    return []byte("$" + strconv.Itoa(len(m.Key)) + "\r\n" + m.Key + "\r\n" +
        "$" + strconv.Itoa(len(m.Value)) + "\r\n" + m.Value + "\r\n")
}

func (m *SetMessage) Handle(conn net.Conn, store *store.Store) error {
    store.Set(m.Key, m.Value, m.ExpireTimeMS)
    _, err := conn.Write([]byte("+OK\r\n"))
    return err
}
```

**`commands/Get.go`**
```go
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
    if err != nil || value == nil {
        return NewBulkStringMessage(nil).Handle(conn, store)
    }
    return NewBulkStringMessage(&value.Value).Handle(conn, store)
}
```

**`commands/Delete.go`**
```go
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
    return err
}
```

Add the new cases to `dispatchCommand`:
```go
case "SET":
    commands.NewSetMessage(tokens[1:]).Handle(conn, store)
case "GET":
    commands.NewGetMessage(tokens[1:]).Handle(conn, store)
case "DEL", "DELETE":
    commands.NewDeleteMessage(tokens[1:]).Handle(conn, store)
```

Test:
```
redis-cli SET name "Redis"
# → OK
redis-cli GET name
# → "Redis"
redis-cli DEL name
# → (integer) 1
redis-cli GET name
# → (nil)
```

---

## Step 6 — INCR, DECR, and EXISTS

These three commands demonstrate treating stored strings as integers. INCR and DECR initialize missing keys to `1` / `-1` rather than erroring.

**`commands/Incr.go`**
```go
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
        return NewIntegerMessage(1).Handle(conn, store)
    }

    currentValue, err := strconv.Atoi(value.Value)
    if err != nil {
        return err
    }
    newValue := currentValue + 1
    store.Set(m.Key, strconv.Itoa(newValue), -1)
    return NewIntegerMessage(newValue).Handle(conn, store)
}
```

**`commands/Decr.go`**
```go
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
        return NewIntegerMessage(-1).Handle(conn, store)
    }

    currentValue, err := strconv.Atoi(value.Value)
    if err != nil {
        return err
    }
    newValue := currentValue - 1
    store.Set(m.Key, strconv.Itoa(newValue), -1)
    return NewIntegerMessage(newValue).Handle(conn, store)
}
```

**`commands/Exists.go`**
```go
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
        return NewIntegerMessage(0).Handle(conn, store)
    }
    return NewIntegerMessage(1).Handle(conn, store)
}
```

Add the final dispatch cases:
```go
case "INCR":
    commands.NewIncrMessage(tokens[1:]).Handle(conn, store)
case "DECR":
    commands.NewDecrMessage(tokens[1:]).Handle(conn, store)
case "EXISTS":
    commands.NewExistsMessage(tokens[1:]).Handle(conn, store)
```

Test:
```
redis-cli INCR counter
# → (integer) 1
redis-cli INCR counter
# → (integer) 2
redis-cli DECR counter
# → (integer) 1
redis-cli EXISTS counter
# → (integer) 1
redis-cli EXISTS missing
# → (integer) 0
```

---

## Running the end-to-end tests

The project includes e2e tests that drive `redis-cli` against a live server:

```
go test -tags e2e ./...
```

These tests require `redis-cli` to be installed (`brew install redis` on macOS).
