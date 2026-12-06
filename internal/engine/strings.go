package engine

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrEmptyKey        = errors.New("empty key")
	ErrNotInteger      = errors.New("value is not a signed decimal integer")
	ErrIntegerOverflow = errors.New("integer overflow")
)

// Pair is a key and string value to store.
type Pair struct {
	Key   string
	Value string
}

// SetMany commits the pairs in order. The last value for a duplicate key wins.
func (e *Engine) SetMany(pairs []Pair) error {
	batch := make([]Mutation, len(pairs))
	for i, pair := range pairs {
		if pair.Key == "" {
			return ErrEmptyKey
		}
		batch[i] = Mutation{Kind: MutationSet, Key: pair.Key, Value: pair.Value}
	}
	return e.commit(batch...)
}

// Range returns keys in bytewise order. An empty endpoint has no bound.
func (e *Engine) Range(start, end string) []string {
	now := e.now().UnixNano()
	keys := slices.DeleteFunc(e.entries.Keys(), func(key string) bool {
		_, live := e.lookup(key, now)
		return !live || (start != "" && key < start) || (end != "" && key > end)
	})
	slices.Sort(keys)
	return keys
}

// Adjust adds delta to a signed decimal string, starting at zero if absent.
func (e *Engine) Adjust(key string, delta int64) (int64, error) {
	var current int64
	entry, found, err := e.lookupKind(key, StringKind)
	if err != nil {
		return 0, err
	}
	if found {
		value := entry.Text
		digits := value
		if strings.HasPrefix(digits, "+") || strings.HasPrefix(digits, "-") {
			digits = digits[1:]
		}
		if digits == "" || strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return 0, ErrNotInteger
		}
		var err error
		current, err = strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, ErrIntegerOverflow
		}
	}
	if (delta > 0 && current > math.MaxInt64-delta) ||
		(delta < 0 && current < math.MinInt64-delta) {
		return 0, ErrIntegerOverflow
	}
	next := current + delta
	entry.Kind = StringKind
	entry.Text = strconv.FormatInt(next, 10)
	if err := e.putEntry(key, entry); err != nil {
		return 0, err
	}
	return next, nil
}

// Flush commits a clear marker and replaces the index.
func (e *Engine) Flush() error {
	return e.commit(Mutation{Kind: MutationClear})
}
