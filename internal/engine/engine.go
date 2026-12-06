// Package engine implements database operations independently of terminal I/O.
package engine

import (
	"errors"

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
)

// Mutation describes a string write, deletion, or database clear.
type Mutation struct {
	Kind  MutationKind
	Key   string
	Value string
}

// PersistFunc records a batch before it becomes visible. An error leaves the
// index unchanged. Callers must stop on uncertain I/O errors.
type PersistFunc func([]Mutation) error

// Engine stores string entries and is used by a single command loop.
type Engine struct {
	entries index.Table[string]
	persist PersistFunc
}

// New creates an empty engine. A nil persist function keeps writes in memory.
func New(persist PersistFunc) *Engine {
	return &Engine{persist: persist}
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
	case MutationSet:
		e.entries.Put(m.Key, m.Value)
	case MutationDelete:
		e.entries.Delete(m.Key)
	case MutationClear:
		e.entries = index.Table[string]{}
	}
}

func (e *Engine) commit(batch ...Mutation) error {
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

// Get returns the value and whether it exists.
func (e *Engine) Get(key string) (string, bool) {
	return e.entries.Get(key)
}

// Exists reports whether a key is present.
func (e *Engine) Exists(key string) bool {
	_, found := e.Get(key)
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
