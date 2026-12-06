// Package engine implements database operations independently of terminal I/O.
package engine

import (
	"errors"
	"time"

	"github.com/mairesse24/ExcluDB/internal/index"
)

// ErrBatchTooLarge indicates a rejected batch that did not attempt a write.
var ErrBatchTooLarge = errors.New("mutation batch exceeds frame limits")

// MutationKind identifies an operation that changes the committed index.
type MutationKind uint8

const (
	MutationSet MutationKind = iota + 1
	MutationDelete
	MutationClear
	MutationPutEntry
)

// Mutation describes a string write, deletion, or database clear.
type Mutation struct {
	Kind  MutationKind
	Key   string
	Value string
	Entry *Entry
}

// PersistFunc records a batch before it becomes visible. An error leaves the
// index unchanged. Callers must stop on uncertain I/O errors.
type PersistFunc func([]Mutation) error

// Engine stores typed entries and is used by a single command loop.
type Engine struct {
	entries index.Table[Entry]
	now     func() time.Time
	persist PersistFunc
	txn     *transaction
}

// New creates an empty engine. A nil persist function keeps writes in memory.
func New(persist PersistFunc) *Engine {
	return &Engine{persist: persist, now: time.Now}
}

// Replay restores a batch already validated by storage without writing it again.
func (e *Engine) Replay(batch []Mutation) {
	for _, m := range batch {
		e.apply(m)
	}
}

// SetPersistence attaches the log after startup replay.
func (e *Engine) SetPersistence(persist PersistFunc) {
	e.persist = persist
}

func (e *Engine) apply(m Mutation) {
	switch m.Kind {
	case MutationSet, MutationPutEntry:
		e.entries.Put(m.Key, mutationEntry(m).clone())
	case MutationDelete:
		e.entries.Delete(m.Key)
	case MutationClear:
		e.entries = index.Table[Entry]{}
	}
}

func mutationEntry(m Mutation) Entry {
	if m.Kind == MutationPutEntry {
		return *m.Entry
	}
	return Entry{Kind: StringKind, Text: m.Value}
}

func (e *Engine) commit(batch ...Mutation) error {
	if e.txn != nil {
		e.txn.stage(batch)
		return nil
	}
	return e.persistBatch(batch)
}

func (e *Engine) persistBatch(batch []Mutation) error {
	if e.persist != nil {
		if err := e.persist(batch); err != nil {
			return err
		}
	}
	e.Replay(batch)
	return nil
}

// Set inserts or overwrites a value.
func (e *Engine) Set(key, value string) error {
	return e.commit(Mutation{Kind: MutationSet, Key: key, Value: value})
}

// Get returns a live string value, or a type error for other live entries.
func (e *Engine) Get(key string) (string, bool, error) {
	entry, found, err := e.lookupKind(key, StringKind)
	return entry.Text, found, err
}

// Exists reports whether a key of any type is live.
func (e *Engine) Exists(key string) bool {
	_, found := e.lookup(key, e.now().UnixNano())
	return found
}

// Delete removes an existing entry and reports whether it was removed.
func (e *Engine) Delete(key string) (bool, error) {
	if !e.Exists(key) {
		return false, nil
	}
	if err := e.commit(Mutation{Kind: MutationDelete, Key: key}); err != nil {
		return false, err
	}
	return true, nil
}
