//go:build e2e

package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

var testAddr string

func TestMain(m *testing.M) {
	port, err := freePort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "free port: %v\n", err)
		os.Exit(1)
	}
	testAddr = "127.0.0.1:" + port

	stop, err := startServer(testAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start server: %v\n", err)
		os.Exit(1)
	}
	defer stop()

	if err := waitForServer(testAddr); err != nil {
		fmt.Fprintf(os.Stderr, "wait for server: %v\n", err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func TestE2E(t *testing.T) {
	requireRedisCLI(t)

	t.Run("ping", func(t *testing.T) {
		if got := redisCLI(t, "PING"); got != "PONG" {
			t.Fatalf("PING: got %q, want PONG", got)
		}
	})

	t.Run("echo", func(t *testing.T) {
		if got := redisCLI(t, "ECHO", "hello"); got != "hello" {
			t.Fatalf("ECHO: got %q, want hello", got)
		}
	})

	t.Run("set and get", func(t *testing.T) {
		key := "e2e-set-get"
		if got := redisCLI(t, "SET", key, "world"); got != "OK" {
			t.Fatalf("SET: got %q, want OK", got)
		}
		if got := redisCLI(t, "GET", key); got != "world" {
			t.Fatalf("GET: got %q, want world", got)
		}
	})

	t.Run("set with expiry", func(t *testing.T) {
		key := "e2e-expire"
		if got := redisCLI(t, "SET", key, "temp", "PX", "200"); got != "OK" {
			t.Fatalf("SET PX: got %q, want OK", got)
		}
		if got := redisCLI(t, "GET", key); got != "temp" {
			t.Fatalf("GET before expiry: got %q, want temp", got)
		}
		time.Sleep(300 * time.Millisecond)
		if got := redisCLI(t, "GET", key); !isNil(got) {
			t.Fatalf("GET after expiry: got %q, want nil", got)
		}
	})

	t.Run("delete", func(t *testing.T) {
		key := "e2e-del"
		redisCLI(t, "SET", key, "gone")
		if got := redisCLI(t, "DEL", key); got != "1" {
			t.Fatalf("DEL existing key: got %q, want 1", got)
		}
		if got := redisCLI(t, "GET", key); !isNil(got) {
			t.Fatalf("GET after DEL: got %q, want nil", got)
		}
		if got := redisCLI(t, "DEL", key); got != "0" {
			t.Fatalf("DEL missing key: got %q, want 0", got)
		}
	})

	t.Run("incr and decr", func(t *testing.T) {
		key := "e2e-incr-decr"
		if got := redisCLI(t, "INCR", key); got != "1" {
			t.Fatalf("INCR: got %q, want 1", got)
		}
		if got := redisCLI(t, "DECR", key); got != "0" {
			t.Fatalf("DECR: got %q, want 0", got)
		}
	})

	t.Run("exists", func(t *testing.T) {
		key := "e2e-exists"
		if got := redisCLI(t, "EXISTS", key); got != "0" {
			t.Fatalf("EXISTS: got %q, want 0", got)
		}
		redisCLI(t, "SET", key, "value")
		if got := redisCLI(t, "EXISTS", key); got != "1" {
			t.Fatalf("EXISTS: got %q, want 1", got)
		}
	})
}

func TestE2EConcurrentIncrDecr(t *testing.T) {
	requireRedisCLI(t)
	t.Run("many clients incr", func(t *testing.T) {
		const clients = 100
		key := "e2e-concurrent-incr"

		redisCLI(t, "DEL", key)
		redisCLI(t, "SET", key, "0")

		runConcurrent(t, clients, func() error {
			_, err := redisCommand(testAddr, "INCR", key)
			return err
		})

		want := strconv.Itoa(clients)
		if got := redisCLI(t, "GET", key); got != want {
			t.Fatalf("GET after %d concurrent INCR: got %q, want %q (lost updates indicate non-atomic INCR)", clients, got, want)
		}
	})

	t.Run("balanced incr and decr", func(t *testing.T) {
		const clients = 50
		const opsPerClient = 20
		key := "e2e-concurrent-incr-decr"

		redisCLI(t, "DEL", key)
		redisCLI(t, "SET", key, "0")

		var wg sync.WaitGroup
		errs := make(chan error, clients*2)

		for range clients {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range opsPerClient {
					if _, err := redisCommand(testAddr, "INCR", key); err != nil {
						errs <- err
						return
					}
				}
			}()
		}
		for range clients {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range opsPerClient {
					if _, err := redisCommand(testAddr, "DECR", key); err != nil {
						errs <- err
						return
					}
				}
			}()
		}

		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}

		if got := redisCLI(t, "GET", key); got != "0" {
			t.Fatalf("GET after balanced concurrent INCR/DECR: got %q, want 0 (race indicates non-atomic updates)", got)
		}
	})
}

func runConcurrent(t *testing.T, n int, fn func() error) {
	t.Helper()

	var wg sync.WaitGroup
	errs := make(chan error, n)

	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(); err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func redisCommand(addr string, args ...string) (string, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	var cmd strings.Builder
	fmt.Fprintf(&cmd, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&cmd, "$%d\r\n%s\r\n", len(arg), arg)
	}
	if _, err := conn.Write([]byte(cmd.String())); err != nil {
		return "", err
	}

	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)

	switch {
	case strings.HasPrefix(line, ":"):
		return line[1:], nil
	case strings.HasPrefix(line, "+"):
		return line[1:], nil
	case strings.HasPrefix(line, "-"):
		return "", fmt.Errorf("redis error: %s", line[1:])
	default:
		return "", fmt.Errorf("unexpected redis response: %q", line)
	}
}

func requireRedisCLI(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("redis-cli"); err != nil {
		t.Skip("redis-cli not found in PATH")
	}
}

func redisCLI(t *testing.T, args ...string) string {
	t.Helper()
	requireRedisCLI(t)

	host, port, err := net.SplitHostPort(testAddr)
	if err != nil {
		t.Fatalf("split test addr: %v", err)
	}

	cliArgs := append([]string{"-h", host, "-p", port}, args...)
	out, err := exec.Command("redis-cli", cliArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("redis-cli %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func isNil(s string) bool {
	return s == "" || s == "(nil)"
}

func freePort() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return fmt.Sprintf("%d", port), nil
}
