package engine

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"
)

func TestExpiryAcrossCommands(t *testing.T) {
	now := time.Unix(1_800_000_000, 100)
	var log []Mutation
	db := New(func(batch []Mutation) error {
		log = append(log, batch...)
		return nil
	})
	db.now = func() time.Time { return now }
	if err := db.Set("counter", "1"); err != nil {
		t.Fatal(err)
	}
	if n := db.TTL("counter"); n != -1 {
		t.Fatalf("new string TTL = %d", n)
	}
	if ok, err := db.Expire("counter", math.MaxInt64); ok || !errors.Is(err, ErrIntegerOverflow) || len(log) != 1 {
		t.Fatalf("overflow: %t, %v, writes=%d", ok, err, len(log))
	}
	if ok, err := db.Expire("counter", 2); !ok || err != nil {
		t.Fatalf("expire: %t, %v", ok, err)
	}
	if n, err := db.Adjust("counter", 1); n != 2 || err != nil {
		t.Fatalf("adjust: %d, %v", n, err)
	}
	now = now.Add(1500 * time.Millisecond)
	restored := New(nil)
	restored.now = db.now
	restored.Replay(log)
	if ttl := restored.TTL("counter"); ttl != 0 {
		t.Fatalf("restored TTL = %d, want 0", ttl)
	}
	now = now.Add(500 * time.Millisecond)
	if keys := restored.Range("", ""); len(keys) != 0 || restored.TTL("counter") != -2 || restored.Exists("counter") {
		t.Fatalf("expired key still live, range=%v", keys)
	}
	if n, err := restored.Adjust("counter", 1); n != 1 || err != nil || restored.TTL("counter") != -1 {
		t.Fatalf("expired counter was not recreated: %d, %v", n, err)
	}
	if ok, err := restored.Expire("counter", 0); !ok || err != nil || restored.Exists("counter") {
		t.Fatalf("immediate expiration: %t, %v", ok, err)
	}
}

func TestCollectionOwnershipAndFailedPublication(t *testing.T) {
	failure := errors.New("sync failed")
	db := New(nil)
	if _, err := db.HSet("hash", "field", "original"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Push("list", "one", false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Push("list", "two", false); err != nil {
		t.Fatal(err)
	}
	fields, _ := db.HGetAll("hash")
	items, _ := db.LRange("list", 0, -1)
	fields[0].Value = "alias"
	items[0] = "alias"

	db.SetPersistence(func([]Mutation) error { return failure })
	if _, err := db.HSet("hash", "field", "new"); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if _, err := db.LPop("list"); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if _, err := db.Expire("hash", 1); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	value, err := db.HGet("hash", "field")
	if value != "original" || err != nil || db.TTL("hash") != -1 {
		t.Fatalf("hash changed: %q, %v", value, err)
	}
	original, err := db.LRange("list", math.MinInt64, math.MaxInt64)
	if !slices.Equal(original, []string{"one", "two"}) || err != nil {
		t.Fatalf("list changed: %v, %v", original, err)
	}
	if _, err := db.Adjust("list", 1); !errors.Is(err, ErrWrongType) {
		t.Fatalf("adjust wrong type: %v", err)
	}
}
