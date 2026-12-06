package engine

import (
	"errors"
	"math"
	"slices"
	"time"
)

var ErrWrongType = errors.New("wrong type")

type EntryKind uint8

const (
	StringKind EntryKind = iota + 1
	HashKind
	ListKind
)

// Entry is a complete typed snapshot. Deadline is Unix nanoseconds, or zero
// for a persistent key. Fields are sorted by their bytewise names.
type Entry struct {
	Kind     EntryKind
	Text     string
	Fields   []Pair
	Items    []string
	Deadline int64
}

func (v Entry) clone() Entry {
	v.Fields = slices.Clone(v.Fields)
	v.Items = slices.Clone(v.Items)
	return v
}

func (e *Engine) lookup(key string, now int64) (Entry, bool) {
	if e.txn != nil {
		if m, staged := e.txn.changes.Get(key); staged {
			if m.Kind == MutationDelete {
				return Entry{}, false
			}
			v := mutationEntry(m)
			if v.expired(now) {
				// Retain a tombstone so a replaced committed value cannot reappear.
				e.txn.changes.Put(key, Mutation{Kind: MutationDelete, Key: key})
				return Entry{}, false
			}
			return v, true
		}
		if e.txn.cleared {
			return Entry{}, false
		}
	}
	v, found := e.entries.Get(key)
	if found && v.expired(now) {
		e.entries.Delete(key)
		return Entry{}, false
	}
	return v, found
}

func (v Entry) expired(now int64) bool {
	return v.Deadline != 0 && v.Deadline <= now
}

func (e *Engine) lookupKind(key string, kind EntryKind) (Entry, bool, error) {
	entry, found := e.lookup(key, e.now().UnixNano())
	if found && entry.Kind != kind {
		return Entry{}, false, ErrWrongType
	}
	return entry, found, nil
}

func (e *Engine) putEntry(key string, entry Entry) error {
	if entry.Kind == StringKind && entry.Deadline == 0 {
		return e.Set(key, entry.Text)
	}
	return e.commit(Mutation{Kind: MutationPutEntry, Key: key, Entry: &entry})
}

func (e *Engine) Expire(key string, seconds int64) (bool, error) {
	now := e.now().UnixNano()
	entry, found := e.lookup(key, now)
	if !found {
		return false, nil
	}
	if seconds <= 0 {
		err := e.commit(Mutation{Kind: MutationDelete, Key: key})
		return err == nil, err
	}
	if seconds > math.MaxInt64/int64(time.Second) {
		return false, ErrIntegerOverflow
	}
	delta := seconds * int64(time.Second)
	if now > math.MaxInt64-delta || now+delta <= 0 {
		return false, ErrIntegerOverflow
	}
	entry = entry.clone()
	entry.Deadline = now + delta
	err := e.putEntry(key, entry)
	return err == nil, err
}

func (e *Engine) TTL(key string) int64 {
	now := e.now().UnixNano()
	entry, found := e.lookup(key, now)
	if !found {
		return -2
	}
	if entry.Deadline == 0 {
		return -1
	}
	return int64((uint64(entry.Deadline) - uint64(now)) / uint64(time.Second))
}
