package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIPersistence(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "data.db")
	run := func(input, want string) {
		t.Helper()
		stdout, stderr, err := runProcess(t, binary, dir, input)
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
	checkGrowth := func(before, after []byte) {
		t.Helper()
		if len(after) <= len(before) || !bytes.HasPrefix(after, before) {
			t.Fatal("successful mutation should extend the existing log")
		}
	}

	run("SET key old\nEXIT\n", "OK\n")
	first := readLog()
	checkGrowth(nil, first)
	run("SET key \"値 with spaces\"\nSET empty \"\"\nSET delete-me initial\nEXIT\n", "OK\nOK\nOK\n")
	second := readLog()
	checkGrowth(first, second)
	run("GET key\nGET empty\nEXISTS empty\nDEL absent\nEXIT\n", "値 with spaces\n\n1\n0\n")
	if !bytes.Equal(second, readLog()) {
		t.Fatal("read-only commands or missing DELETE changed the log")
	}

	killAfterReply(t, binary, dir, "SET crash \"résumé テスト\"\n", "OK\n")
	afterSet := readLog()
	checkGrowth(second, afterSet)
	run("GET crash\nEXIT\n", "résumé テスト\n")
	killAfterReply(t, binary, dir, "DEL delete-me\n", "1\n")
	checkGrowth(afterSet, readLog())
	run("GET crash\nGET delete-me\nEXISTS delete-me\nGET key\nEXIT\n", "résumé テスト\n\n0\n値 with spaces\n")

	run("DEL crash\nEXIT\n", "1\n")
	run("EXISTS crash\nEXIT\n", "0\n")
}

func TestCLIRejectsUnavailableOrCorruptLog(t *testing.T) {
	binary := buildCLI(t)
	for _, name := range []string{"directory", "checksum"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "data.db")
			if name == "directory" {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				stdout, stderr, err := runProcess(t, binary, dir, "SET original value\n")
				if err != nil || stdout != "OK\n" || stderr != "" {
					t.Fatalf("fixture setup failed: %q, %q, %v", stdout, stderr, err)
				}
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				data[len(data)-1] ^= 1
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			stdout, stderr, err := runProcess(t, binary, dir, "SET key value\n")
			if err == nil || stdout != "" || !strings.Contains(stderr, "open data.db:") {
				t.Fatalf("exit = %v, stdout = %q, stderr = %q, want fatal startup error on stderr only", err, stdout, stderr)
			}
			if name == "checksum" && !strings.Contains(stderr, "frame checksum") {
				t.Fatalf("expected checksum error, got %q", stderr)
			}
		})
	}
}

func runProcess(t *testing.T, binary, dir, input string) (string, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	return string(stdout), stderr.String(), err
}

func killAfterReply(t *testing.T, binary, dir, input, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	if _, err := io.WriteString(stdin, input); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, len(want))
	if _, err := io.ReadFull(bufio.NewReader(stdout), reply); err != nil || string(reply) != want {
		t.Fatalf("reply = %q (%v), want %q before killing the process", reply, err, want)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil || stderr.Len() != 0 {
		t.Fatalf("killed process exit = %v, stderr = %q", err, stderr.String())
	}
}
