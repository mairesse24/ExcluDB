package engine

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestTransactionPublishesOnlyAfterPersistence(t *testing.T) {
	db := New(nil)
	if err := db.Set("old", "committed"); err != nil {
		t.Fatal(err)
	}
	if err := db.Begin(); err != nil {
		t.Fatal(err)
	}
	if err := db.Set("old", "updated"); err != nil {
		t.Fatal(err)
	}
	if err := db.Set("new", "staged"); err != nil {
		t.Fatal(err)
	}

	for _, failure := range []error{ErrBatchTooLarge, errors.New("sync failed"), nil} {
		calls := 0
		db.SetPersistence(func(batch []Mutation) error {
			calls++
			if entry, ok := db.entries.Get("old"); !ok || entry.Text != "committed" {
				t.Fatal("committed index changed before persistence")
			}
			if _, ok := db.entries.Get("new"); ok || !slices.Equal(batch, []Mutation{
				{Kind: MutationSet, Key: "new", Value: "staged"},
				{Kind: MutationSet, Key: "old", Value: "updated"},
			}) {
				t.Fatalf("unexpected publication or batch: %+v", batch)
			}
			return failure
		})
		if err := db.Commit(); err != failure || calls != 1 {
			t.Fatalf("Commit = %v, persistence calls = %d", err, calls)
		}
		if failure != nil {
			if entry, _ := db.entries.Get("old"); entry.Text != "committed" || db.txn == nil {
				t.Fatal("failure changed committed state or discarded staged state")
			}
		}
	}
	if entry, ok := db.entries.Get("new"); !ok || entry.Text != "staged" || db.txn != nil {
		t.Fatal("successful commit did not publish and close the transaction")
	}
}

func TestTransactionExpiryDoesNotUncoverReplacedValue(t *testing.T) {
	for _, readBeforeCommit := range []bool{false, true} {
		now := time.Unix(1_800_000_000, 0)
		db := New(nil)
		db.now = func() time.Time { return now }
		if err := db.Set("key", "older"); err != nil {
			t.Fatal(err)
		}
		if err := db.Begin(); err != nil {
			t.Fatal(err)
		}
		if _, err := db.HSet("hash", "field", "staged"); err != nil {
			t.Fatal(err)
		}
		if ok, err := db.Expire("key", 1); !ok || err != nil {
			t.Fatalf("Expire = %t, %v", ok, err)
		}
		now = now.Add(time.Second)
		if readBeforeCommit && (db.Exists("key") || db.TTL("key") != -2 || !slices.Equal(db.Range("", ""), []string{"hash"})) {
			t.Fatal("expired staged replacement exposed the older value")
		}
		var batch []Mutation
		db.SetPersistence(func(m []Mutation) error { batch = m; return nil })
		if err := db.Commit(); err != nil {
			t.Fatal(err)
		}
		restarted := New(nil)
		restarted.Replay([]Mutation{{Kind: MutationSet, Key: "key", Value: "older"}})
		restarted.Replay(batch)
		if db.Exists("key") || restarted.Exists("key") {
			t.Fatal("expired replacement reappeared after commit or replay")
		}
	}
}
