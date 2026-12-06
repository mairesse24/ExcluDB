package engine

import (
	"errors"
	"slices"

	"github.com/mairesse24/ExcluDB/internal/index"
)

var (
	ErrTransactionActive = errors.New("transaction already active")
	ErrNoTransaction     = errors.New("no active transaction")
)

// transaction holds the final mutation for each staged key. A clear hides
// everything committed and discards writes staged before the clear.
type transaction struct {
	changes index.Table[Mutation]
	cleared bool
}

func (e *Engine) Begin() error {
	if e.txn != nil {
		return ErrTransactionActive
	}
	e.txn = &transaction{}
	return nil
}

func (e *Engine) Abort() error {
	if e.txn == nil {
		return ErrNoTransaction
	}
	e.txn = nil
	return nil
}

func (e *Engine) Commit() error {
	if e.txn == nil {
		return ErrNoTransaction
	}
	batch := e.txn.batch(e.now().UnixNano())
	if len(batch) > 0 {
		if err := e.persistBatch(batch); err != nil {
			return err
		}
	}
	e.txn = nil
	return nil
}

func (tx *transaction) stage(batch []Mutation) {
	for _, m := range batch {
		if m.Kind == MutationClear {
			tx.changes = index.Table[Mutation]{}
			tx.cleared = true
			continue
		}
		if m.Entry != nil {
			entry := m.Entry.clone()
			m.Entry = &entry
		}
		tx.changes.Put(m.Key, m)
	}
}

func (tx *transaction) batch(now int64) []Mutation {
	keys := tx.changes.Keys()
	slices.Sort(keys)
	batch := make([]Mutation, 0, len(keys)+1)
	if tx.cleared {
		batch = append(batch, Mutation{Kind: MutationClear})
	}
	for _, key := range keys {
		m, _ := tx.changes.Get(key)
		if m.Entry != nil && m.Entry.expired(now) {
			m = Mutation{Kind: MutationDelete, Key: key}
		}
		batch = append(batch, m)
	}
	return batch
}

// visibleKeys returns candidates for RANGE. The caller filters tombstones
// and expired entries using the same lookup as the other commands.
func (e *Engine) visibleKeys() []string {
	if e.txn == nil {
		return e.entries.Keys()
	}
	staged := e.txn.changes.Keys()
	if e.txn.cleared {
		return staged
	}
	keys := e.entries.Keys()
	for _, key := range staged {
		if _, found := e.entries.Get(key); !found {
			keys = append(keys, key)
		}
	}
	return keys
}
