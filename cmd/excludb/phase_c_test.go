package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransactionProcess(t *testing.T) {
	binaryPath := buildCLI(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "data.db")
	run := func(input, want string) {
		t.Helper()
		stdout, stderr, err := runProcess(t, binaryPath, dir, input)
		if err != nil || stdout != want || stderr != "" {
			t.Fatalf("exit = %v, stdout = %q, stderr = %q, want %q", err, stdout, stderr, want)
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
	run("SET key old\nSET counter 10\nHSET h field old\nRPUSH l original\n",
		"OK\nOK\n1\n1\n")
	prefix := readLog()
	run("BEGIN extra\nCOMMIT\nABORT\nBEGIN\nBEGIN\nCOMMIT\n",
		"ERR wrong number of arguments\nERR no active transaction\nERR no active transaction\nOK\nERR transaction already active\nOK\n")
	run("BEGIN\nMSET key new extra added\nMSET key invalid \"\" rejected\nINCR counter\nHSET h field new\nRPUSH l staged\nDEL key\n"+
		"MGET key extra counter\nEXISTS key\nTTL extra\nHGET h field\nLRANGE l 0 -1\nRANGE \"\" \"\"\nABORT\n"+
		"MGET key extra counter\nHGET h field\nLRANGE l 0 -1\n",
		"OK\nOK\nERR empty key\n11\n0\n2\n1\nnil\nadded\n11\n0\n-1\nnew\noriginal\nstaged\n"+
			"counter\nextra\nh\nl\nEND\nOK\nold\nnil\n10\nold\noriginal\n")
	run("BEGIN\nSET omitted eof\n", "OK\nOK\n")
	run("BEGIN\nFLUSHDB\nEXISTS key\nEXIT\n", "OK\nOK\n0\n")
	killAfterReply(t, binaryPath, dir, "BEGIN\nSET killed staged\n", "OK\nOK\n")
	run("GET key\nGET omitted\nGET killed\n", "old\n\n\n")
	run("BEGIN\nSET key changed\nSET large "+strings.Repeat("x", 16<<20)+"\nCOMMIT\nGET key\nABORT\nGET key\n",
		"OK\nOK\nOK\nERR mutation batch too large\nchanged\nOK\nold\n")
	if !bytes.Equal(prefix, readLog()) {
		t.Fatal("aborts, empty commit or invalid commit changed the log")
	}

	killAfterReply(t, binaryPath, dir, "BEGIN\nSET before-clear lost\nFLUSHDB\nLPUSH fresh item\nSET new value\nRANGE \"\" \"\"\nCOMMIT\n",
		"OK\nOK\nOK\n1\nOK\nfresh\nnew\nEND\nOK\n")
	full := readLog()
	if !bytes.HasPrefix(full, prefix) || len(full)-len(prefix) <= 17 {
		t.Fatal("commit did not extend the log")
	}
	frame := full[len(prefix):]
	if int(binary.BigEndian.Uint32(frame[5:9])) != len(frame)-17 ||
		binary.BigEndian.Uint32(frame[13:17]) != 3 {
		t.Fatal("commit did not append one frame containing clear and two writes")
	}
	run("RANGE \"\" \"\"\nGET key\nLRANGE fresh 0 -1\nGET new\n", "fresh\nnew\nEND\n\nitem\nvalue\n")

	if err := os.WriteFile(path, full[:len(full)-1], 0600); err != nil {
		t.Fatal(err)
	}
	run("GET key\nEXISTS new\nEXISTS fresh\n", "old\n0\n0\n")
	if !bytes.Equal(prefix, readLog()) {
		t.Fatal("torn commit was not repaired back to the previous frame")
	}
}
