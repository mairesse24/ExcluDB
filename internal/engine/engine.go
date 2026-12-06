// Package engine implements database operations independently of terminal I/O.
package engine

import "github.com/mairesse24/ExcluDB/internal/index"

// MutationKind identifies an operation that changes the committed index.
type MutationKind uint8

const (
	MutationSet MutationKind = iota + 1
	MutationDelete
)

// Mutation describes a single string write or deletion.
type Mutation struct {
	Kind  MutationKind
	Key   string
	Value string
}

// PersistFunc records a mutation before it becomes visible. An error leaves the
// index unchanged. Callers must stop on error because the log may have changed.
type PersistFunc func(Mutation) error

// Engine stores string entries and is used by a single command loop.
type Engine struct {
	entries index.Table[string]
	persist PersistFunc
}

// New creates an empty engine. A nil persist function keeps writes in memory.
func New(persist PersistFunc) *Engine {
	return &Engine{persist: persist}
}

// Set inserts or overwrites a value.
func (e *Engine) Set(key, value string) error {
	if e.persist != nil {
		if err := e.persist(Mutation{Kind: MutationSet, Key: key, Value: value}); err != nil {
			return err
		}
	}
	e.entries.Put(key, value)
	return nil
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
	if e.persist != nil {
		if err := e.persist(Mutation{Kind: MutationDelete, Key: key}); err != nil {
			return false, err
		}
	}
	return e.entries.Delete(key), nil
}
