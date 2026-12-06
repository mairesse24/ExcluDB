package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseAProcess(t *testing.T) {
	binaryPath := buildCLI(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "data.db")
	run := func(input, want string) {
		t.Helper()
		stdout, stderr, err := runProcess(t, binaryPath, dir, input)
		if err != nil || stdout != want || stderr != "" {
			t.Fatalf("exit = %v, stdout = %q, stderr = %q, want stdout %q", err, stdout, stderr, want)
		}
	}
	readLog := func() []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	run("SET legacy keep\n", "OK\n")
	old := readLog()
	killAfterReply(t, binaryPath, dir, "MSET z end B upper a first a last empty \"\" clé value\n", "OK\n")
	after := readLog()
	if !bytes.HasPrefix(after, old) {
		t.Fatal("batch changed historical frames")
	}
	frame := after[len(old):]
	if len(frame) < 17 || int(binary.BigEndian.Uint32(frame[5:9])) != len(frame)-17 ||
		binary.BigEndian.Uint32(frame[13:17]) != 6 {
		t.Fatal("MSET should append one frame containing all six pairs")
	}

	run("MGET a missing empty a legacy\nRANGE \"\" \"\"\nRANGE a legacy\nRANGE z a\nRANGE \"\" B\nRANGE z \"\"\n",
		"last\nnil\n\nlast\nkeep\nB\na\nclé\nempty\nlegacy\nz\nEND\na\nclé\nempty\nlegacy\nEND\nEND\nB\nEND\nz\nEND\n")
	run("MSET a overwritten \"\" bad\nMSET new value dangling\nMSET\nMGET\nMGET a \"\"\nRANGE a\nINCR \"\"\nFLUSHDB extra\nGET a\n",
		"ERR empty key\nERR wrong number of arguments\nERR wrong number of arguments\nERR wrong number of arguments\nERR empty key\nERR wrong number of arguments\nERR empty key\nERR wrong number of arguments\nlast\n")
	if !bytes.Equal(after, readLog()) {
		t.Fatal("read-only or malformed commands changed the log")
	}

	run("INCR up\nDECR down\nSET plus +009\nINCR plus\nSET high 9223372036854775807\nSET low -9223372036854775808\nSET outside 9223372036854775808\n",
		"1\n-1\nOK\n10\nOK\nOK\nOK\n")
	withCounters := readLog()
	run("INCR high\nDECR low\nINCR outside\nDECR a\nINCR empty\nMGET up down plus high low outside\n",
		"ERR integer overflow\nERR integer overflow\nERR integer overflow\nERR value is not an integer\nERR value is not an integer\n1\n-1\n10\n9223372036854775807\n-9223372036854775808\n9223372036854775808\n")
	if !bytes.Equal(withCounters, readLog()) {
		t.Fatal("rejected counter commands changed the log")
	}

	run("MSET a should-not-change large "+strings.Repeat("x", 16<<20)+"\nGET a\n",
		"ERR mutation batch too large\nlast\n")
	if !bytes.Equal(withCounters, readLog()) {
		t.Fatal("oversized command changed the log")
	}
	killAfterReply(t, binaryPath, dir, "FLUSHDB\n", "OK\n")
	cleared := readLog()
	if len(cleared) <= len(withCounters) || !bytes.HasPrefix(cleared, withCounters) {
		t.Fatal("FLUSHDB should append a clear marker")
	}
	run("MGET legacy a up\nRANGE \"\" \"\"\nSET new alive\n", "nil\nnil\nnil\nEND\nOK\n")
	run("RANGE \"\" \"\"\nGET new\nGET legacy\n", "new\nEND\nalive\n\n")
}
