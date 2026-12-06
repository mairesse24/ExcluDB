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
	db = New(func(m Mutation) error {
		calls = append(calls, m)
		value, found := db.Get(m.Key)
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
