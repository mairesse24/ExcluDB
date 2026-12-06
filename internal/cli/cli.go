// Package cli runs the line-oriented ExcluDB protocol.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

// Run reads commands and flushes each response before reading the next line.
// EOF and EXIT end the session. I/O and persistence errors are fatal.
func Run(input io.Reader, output io.Writer, db *engine.Engine) error {
	defer func() { _ = db.Abort() }()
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
	n := len(tokens) - 1
	var validArity bool
	switch command {
	case "SET", "RANGE", "EXPIRE", "HGET", "LPUSH", "RPUSH":
		validArity = n == 2
	case "GET", "DEL", "EXISTS", "INCR", "DECR", "TTL", "HGETALL", "LPOP":
		validArity = n == 1
	case "HSET", "LRANGE":
		validArity = n == 3
	case "EXIT", "FLUSHDB", "BEGIN", "COMMIT", "ABORT":
		validArity = n == 0
	case "MSET":
		validArity = n >= 2 && n%2 == 0
	case "MGET":
		validArity = n >= 1
	default:
		return unknown, false, nil
	}
	if !validArity {
		return arity, false, nil
	}
	if command == "EXIT" {
		return "", true, nil
	}
	reply, err = executeCommand(db, command, tokens[1:])
	switch {
	case errors.Is(err, engine.ErrTransactionActive):
		return "ERR transaction already active", false, nil
	case errors.Is(err, engine.ErrNoTransaction):
		return "ERR no active transaction", false, nil
	case errors.Is(err, engine.ErrWrongType):
		return "ERR wrong type", false, nil
	case errors.Is(err, errInvalidNumber):
		return "ERR invalid integer argument", false, nil
	case errors.Is(err, engine.ErrEmptyKey):
		return "ERR empty key", false, nil
	case errors.Is(err, engine.ErrNotInteger):
		return "ERR value is not an integer", false, nil
	case errors.Is(err, engine.ErrIntegerOverflow):
		return "ERR integer overflow", false, nil
	case errors.Is(err, engine.ErrBatchTooLarge):
		return "ERR mutation batch too large", false, nil
	case err != nil:
		return "", false, fmt.Errorf("persist %s: %w", command, err)
	default:
		return reply, false, nil
	}
}

func executeCommand(db *engine.Engine, command string, args []string) (string, error) {
	switch command {
	case "FLUSHDB":
		return "OK", db.Flush()
	case "BEGIN":
		return "OK", db.Begin()
	case "COMMIT":
		return "OK", db.Commit()
	case "ABORT":
		return "OK", db.Abort()
	case "RANGE":
		keys := db.Range(args[0], args[1])
		return strings.Join(append(keys, "END"), "\n"), nil
	case "MSET":
		pairs := make([]engine.Pair, 0, len(args)/2)
		for i := 0; i < len(args); i += 2 {
			pairs = append(pairs, engine.Pair{Key: args[i], Value: args[i+1]})
		}
		return "OK", db.SetMany(pairs)
	case "MGET":
		values := make([]string, len(args))
		for i, key := range args {
			if key == "" {
				return "", engine.ErrEmptyKey
			}
			value, found, err := db.Get(key)
			if err != nil {
				return "", err
			}
			if !found {
				value = "nil"
			}
			values[i] = value
		}
		return strings.Join(values, "\n"), nil
	}

	key := args[0]
	if key == "" {
		return "", engine.ErrEmptyKey
	}
	switch command {
	case "SET":
		return "OK", db.Set(key, args[1])
	case "GET":
		value, _, err := db.Get(key)
		return value, err
	case "DEL":
		deleted, err := db.Delete(key)
		return flagReply(deleted), err
	case "EXISTS":
		return flagReply(db.Exists(key)), nil
	case "INCR":
		n, err := db.Adjust(key, 1)
		return strconv.FormatInt(n, 10), err
	case "DECR":
		n, err := db.Adjust(key, -1)
		return strconv.FormatInt(n, 10), err
	default:
		return executeTyped(db, command, key, args[1:])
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
