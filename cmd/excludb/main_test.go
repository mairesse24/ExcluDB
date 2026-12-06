package main

import (
	"bufio"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIProcess(t *testing.T) {
	binary := buildCLI(t)

	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "core commands and EXIT",
			input: " \t\nGET key\nset\tkey one\r\nGeT key\nSET key two\nGET key\n" +
				"EXISTS key\nEXISTS Key\nDEL key\nDEL key\nEXISTS key\nGET key\nEXIT\nSET ignored value\n",
			want: "\nOK\none\nOK\ntwo\n1\n0\n1\n0\n0\n\n",
		},
		{
			name: "quoted tokens and EOF without newline",
			input: "SET \"clé space\" \"two words\"\nGET \"clé space\"\n" +
				"SET empty \"\"\nGET empty\nEXISTS empty",
			want: "OK\ntwo words\nOK\n\n1\n",
		},
		{
			name: "malformed commands and recovery",
			input: "SET key\nGET too many\nEXIT extra\nGET \"oops\nGET \"key\"x\n" +
				"GET \"\"\nUNKNOWN\nſET x y\nSET key value\nGET key\n",
			want: "ERR wrong number of arguments\nERR wrong number of arguments\nERR wrong number of arguments\n" +
				"ERR malformed command\nERR malformed command\nERR empty key\nERR unknown command\n" +
				"ERR unknown command\nOK\nvalue\n",
		},
		{name: "empty input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary)
			cmd.Dir = t.TempDir()
			cmd.Stdin = strings.NewReader(tc.input)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			got, err := cmd.Output()
			if err != nil || string(got) != tc.want || stderr.Len() != 0 {
				t.Fatalf("exit = %v, stdout = %q, stderr = %q; want clean exit and stdout %q", err, got, stderr.String(), tc.want)
			}
		})
	}

	t.Run("flush while stdin stays open", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary)
		cmd.Dir = t.TempDir()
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
			cancel()
			if cmd.ProcessState == nil {
				_ = cmd.Wait()
			}
		})
		replies := bufio.NewReader(stdout)
		for _, step := range []struct{ command, reply string }{
			{"GET missing\n", "\n"},
			{"SET key value\n", "OK\n"},
			{"GET key\n", "value\n"},
			{"MGET key missing\n", "value\nnil\n"},
			{"RANGE \"\" \"\"\n", "key\nEND\n"},
		} {
			if _, err := io.WriteString(stdin, step.command); err != nil {
				t.Fatal(err)
			}
			got := make([]byte, len(step.reply))
			_, err := io.ReadFull(replies, got)
			if err != nil || string(got) != step.reply {
				t.Fatalf("after %q, got %q (%v), want %q", step.command, got, err, step.reply)
			}
		}
		if _, err := io.WriteString(stdin, "EXIT\n"); err != nil {
			t.Fatal(err)
		}
		if rest, err := io.ReadAll(replies); err != nil || len(rest) != 0 {
			t.Fatalf("after EXIT, got extra output %q or error %v", rest, err)
		}
		if err := cmd.Wait(); err != nil || stderr.Len() != 0 {
			t.Fatalf("EXIT status = %v, stderr = %q", err, stderr.String())
		}
	})
}

func buildCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "excludb")
	buildCtx, cancelBuild := context.WithTimeout(context.Background(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildCtx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build executable: %v\n%s", err, output)
	}

	return binary
}
