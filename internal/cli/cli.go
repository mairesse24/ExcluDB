// Package cli runs the line-oriented ExcluDB protocol.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

// Run reads commands and flushes each response before reading the next line.
// EOF and EXIT end the session. I/O and persistence errors are fatal.
func Run(input io.Reader, output io.Writer, db *engine.Engine) error {
	in := bufio.NewReader(input)
	out := bufio.NewWriter(output)
	for {
		line, readErr := in.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return fmt.Errorf("read command: %w", readErr)
		}
		if strings.HasSuffix(line, "\n") {
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		}

		tokens, err := tokenize(line)
		switch {
		case err != nil:
			if err := writeReply(out, "ERR malformed command"); err != nil {
				return err
			}
		case len(tokens) > 0:
			reply, exit, err := execute(db, tokens)
			if err != nil || exit {
				return err
			}
			if err := writeReply(out, reply); err != nil {
				return err
			}
		}
		if readErr != nil {
			return nil
		}
	}
}

func execute(db *engine.Engine, tokens []string) (reply string, exit bool, err error) {
	const (
		unknown = "ERR unknown command"
		arity   = "ERR wrong number of arguments"
	)
	if strings.IndexFunc(tokens[0], func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
		return unknown, false, nil
	}
	command := strings.ToUpper(tokens[0])
	var arguments int
	switch command {
	case "SET":
		arguments = 2
	case "GET", "DEL", "EXISTS":
		arguments = 1
	case "EXIT":
		arguments = 0
	default:
		return unknown, false, nil
	}
	if len(tokens)-1 != arguments {
		return arity, false, nil
	}
	if command == "EXIT" {
		return "", true, nil
	}

	key := tokens[1]
	if key == "" {
		return "ERR empty key", false, nil
	}
	switch command {
	case "SET":
		if err := db.Set(key, tokens[2]); err != nil {
			return "", false, fmt.Errorf("persist SET: %w", err)
		}
		return "OK", false, nil
	case "GET":
		value, _ := db.Get(key)
		return value, false, nil
	case "DEL":
		deleted, err := db.Delete(key)
		if err != nil {
			return "", false, fmt.Errorf("persist DEL: %w", err)
		}
		return flagReply(deleted), false, nil
	default: // EXISTS
		return flagReply(db.Exists(key)), false, nil
	}
}

func flagReply(found bool) string {
	if found {
		return "1"
	}
	return "0"
}

func writeReply(out *bufio.Writer, reply string) error {
	if _, err := fmt.Fprintln(out, reply); err != nil {
		return fmt.Errorf("write reply: %w", err)
	}
	if err := out.Flush(); err != nil {
		return fmt.Errorf("flush reply: %w", err)
	}
	return nil
}
