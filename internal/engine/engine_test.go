package engine

import (
	"errors"
	"slices"
	"testing"
)

func TestPersistBeforeMutation(t *testing.T) {
	failure := errors.New("sync failed")
	var calls []Mutation
	var db *Engine
	db = New(func(batch []Mutation) error {
		m := batch[0]
		calls = append(calls, m)
		value, found, _ := db.Get(m.Key)
		switch m.Kind {
		case MutationSet:
			if m.Value == "new" {
				if !found || value != "old" {
					t.Fatal("overwrite became visible before persistence completed")
				}
				return failure
			}
			if found {
				t.Fatal("insert became visible before persistence completed")
			}
		case MutationDelete:
			if !found || value != "old" {
				t.Fatal("entry was deleted before persistence completed")
			}
		}
		return nil
	})

	if err := db.Set("key", "old"); err != nil {
		t.Fatal(err)
	}
	if err := db.Set("key", "new"); !errors.Is(err, failure) {
		t.Fatalf("failed Set = %v, want %v", err, failure)
	}
	if deleted, err := db.Delete("key"); err != nil || !deleted {
		t.Fatalf("Delete(key) = (%t, %v), want (true, nil)", deleted, err)
	}
	if deleted, err := db.Delete("key"); err != nil || deleted || db.Exists("key") {
		t.Fatalf("Delete(missing key) = (%t, %v), want (false, nil) and key absent", deleted, err)
	}

	want := []Mutation{
		{Kind: MutationSet, Key: "key", Value: "old"},
		{Kind: MutationSet, Key: "key", Value: "new"},
		{Kind: MutationDelete, Key: "key"},
	}
	if !slices.Equal(calls, want) {
		t.Fatalf("persistence calls = %+v, want %+v", calls, want)
	}
}

func TestBatchCommitPublishesOnlyAfterPersistence(t *testing.T) {
	failure := errors.New("sync failed")
	pairs := []Pair{{Key: "a", Value: "first"}, {Key: "b", Value: ""}, {Key: "a", Value: "last"}}
	want := []Mutation{
		{Kind: MutationSet, Key: "a", Value: "first"},
		{Kind: MutationSet, Key: "b"},
		{Kind: MutationSet, Key: "a", Value: "last"},
	}
	db := New(nil)
	db.Replay([]Mutation{{Kind: MutationSet, Key: "a", Value: "original"}})
	calls := 0
	db.SetPersistence(func(batch []Mutation) error {
		calls++
		if v, _, _ := db.Get("a"); v != "original" || db.Exists("b") {
			t.Fatal("batch became visible before persistence")
		}
		if !slices.Equal(batch, want) {
			t.Fatalf("persisted batch = %+v, want %+v", batch, want)
		}
		if calls == 1 {
			return failure
		}
		return nil
	})
	if err := db.SetMany([]Pair{{Key: "a", Value: "new"}, {Value: "bad"}}); !errors.Is(err, ErrEmptyKey) || calls != 0 {
		t.Fatalf("invalid SetMany = %v, persistence calls = %d", err, calls)
	}
	if err := db.SetMany(pairs); !errors.Is(err, failure) {
		t.Fatalf("SetMany = %v, want injected failure", err)
	}
	if v, _, _ := db.Get("a"); v != "original" || db.Exists("b") {
		t.Fatal("failed batch changed the index")
	}
	// Use the second simulated call to verify the successful publish path.
	if err := db.SetMany(pairs); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := db.Get("a"); v != "last" || !db.Exists("b") || calls != 2 {
		t.Fatalf("batch did not publish in order, calls = %d", calls)
	}
}
