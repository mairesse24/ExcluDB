package cli

import (
	"errors"
	"strconv"
	"strings"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

var errInvalidNumber = errors.New("invalid integer argument")

func integerArgument(value string) (int64, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if errors.Is(err, strconv.ErrRange) {
		return 0, engine.ErrIntegerOverflow
	}
	if err != nil {
		return 0, errInvalidNumber
	}
	return n, nil
}

func executeTyped(db *engine.Engine, command, key string, args []string) (string, error) {
	switch command {
	case "EXPIRE":
		seconds, err := integerArgument(args[0])
		if err != nil {
			return "", err
		}
		updated, err := db.Expire(key, seconds)
		return flagReply(updated), err
	case "TTL":
		return strconv.FormatInt(db.TTL(key), 10), nil
	case "HSET":
		added, err := db.HSet(key, args[0], args[1])
		return flagReply(added), err
	case "HGET":
		return db.HGet(key, args[0])
	case "HGETALL":
		fields, err := db.HGetAll(key)
		lines := make([]string, 0, len(fields)*2)
		for _, field := range fields {
			lines = append(lines, field.Key, field.Value)
		}
		return strings.Join(lines, "\n"), err
	case "LPUSH", "RPUSH":
		length, err := db.Push(key, args[0], command == "LPUSH")
		return strconv.Itoa(length), err
	case "LPOP":
		return db.LPop(key)
	default: // LRANGE
		start, err := integerArgument(args[0])
		if err != nil {
			return "", err
		}
		end, err := integerArgument(args[1])
		if err != nil {
			return "", err
		}
		items, err := db.LRange(key, start, end)
		return strings.Join(items, "\n"), err
	}
}
