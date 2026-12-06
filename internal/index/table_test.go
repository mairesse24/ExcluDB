package index

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
)

func TestTableOperations(t *testing.T) {
	var table Table[int]
	requireMissing(t, &table, "missing")
	if table.Len() != 0 || len(table.Keys()) != 0 || table.Delete("missing") {
		t.Fatal("zero-value table should be empty")
	}

	table.Put("key", 0)
	requireValue(t, &table, "key", 0)
	table.Put("key", 42)
	requireValue(t, &table, "key", 42)
	if table.Len() != 1 {
		t.Fatalf("Len after overwrite = %d, want 1", table.Len())
	}

	requireMissing(t, &table, "missing")
	if table.Delete("missing") || !table.Delete("key") || table.Delete("key") {
		t.Fatal("Delete should report success only for a live key")
	}
	requireMissing(t, &table, "key")
	if table.Len() != 0 || len(table.Keys()) != 0 {
		t.Fatal("table should be empty after deleting its only entry")
	}
	table.Put("key", 7)
	requireValue(t, &table, "key", 7)
	if table.Len() != 1 {
		t.Fatalf("Len after reinsertion = %d, want 1", table.Len())
	}
}

func TestTableCollisions(t *testing.T) {
	// Select three distinct keys that begin in the same bucket.
	var keys []string
	for i := 0; len(keys) < 3 && i < 1024; i++ {
		key := strconv.Itoa(i)
		if bucketIndex(hashKey(key), initialBuckets) == 0 {
			keys = append(keys, key)
		}
	}
	if len(keys) != 3 {
		t.Fatal("could not find three keys for a single bucket")
	}

	for _, position := range []struct {
		name  string
		index int
	}{{"head", 2}, {"middle", 1}, {"tail", 0}} {
		t.Run(position.name, func(t *testing.T) {
			table := New[int]()
			for i, key := range keys {
				table.Put(key, i)
			}
			for i, key := range keys {
				requireValue(t, table, key, i)
			}
			if !table.Delete(keys[position.index]) || table.Len() != 2 {
				t.Fatal("Delete should remove exactly one colliding entry")
			}
			for i, key := range keys {
				if i == position.index {
					requireMissing(t, table, key)
				} else {
					requireValue(t, table, key, i)
				}
			}
		})
	}
}

func TestTableResizing(t *testing.T) {
	table := New[int]()
	// These keys share a bucket both before and after the first resize.
	var collidingKeys []string
	for i := 0; len(collidingKeys) < 2 && i < 1024; i++ {
		key := "collision-" + strconv.Itoa(i)
		if bucketIndex(hashKey(key), 32) == 0 {
			collidingKeys = append(collidingKeys, key)
		}
	}
	if len(collidingKeys) != 2 {
		t.Fatal("could not find collision across resize")
	}

	wantKeys := append([]string(nil), collidingKeys...)
	for i := 2; i < 256; i++ {
		wantKeys = append(wantKeys, fmt.Sprintf("key-%d", i))
	}

	wantBuckets := 16
	for i, key := range wantKeys {
		table.Put(key, i)
		switch i + 1 {
		case 13, 25, 49, 97, 193:
			wantBuckets *= 2
		}
		if got := len(table.buckets); got != wantBuckets {
			t.Fatalf("capacity after %d distinct inserts = %d, want %d", i+1, got, wantBuckets)
		}
		if i+1 == 12 || i+1 == 13 {
			table.Put(collidingKeys[0], -1)
			requireValue(t, table, collidingKeys[0], -1)
			if table.Len() != i+1 || len(table.buckets) != wantBuckets {
				t.Fatalf("overwrite at %d keys changed size or capacity", i+1)
			}
			table.Put(collidingKeys[0], 0)
		}
		if i+1 == 13 {
			if !table.Delete(collidingKeys[0]) {
				t.Fatal("Delete failed for a key that collided across the resize")
			}
			requireMissing(t, table, collidingKeys[0])
			requireValue(t, table, collidingKeys[1], 1)
			table.Put(collidingKeys[0], 0)
		}
	}
	for i, key := range wantKeys {
		requireValue(t, table, key, i)
	}
	if !table.Delete(collidingKeys[0]) {
		t.Fatal("Delete failed after repeated growth")
	}
	requireMissing(t, table, collidingKeys[0])
	requireValue(t, table, collidingKeys[1], 1)

	wantKeys = wantKeys[1:]
	gotKeys := table.Keys()
	if table.Len() != len(wantKeys) || len(gotKeys) != table.Len() {
		t.Fatalf("after growth and deletion, Len = %d, Keys length = %d, want %d", table.Len(), len(gotKeys), len(wantKeys))
	}
	slices.Sort(wantKeys)
	slices.Sort(gotKeys)
	if !slices.Equal(gotKeys, wantKeys) {
		t.Fatal("Keys after growth and deletion should enumerate each surviving key once")
	}
}

func TestTableKeys(t *testing.T) {
	table := New[string]()
	table.Put("", "empty")
	table.Put("日本語🔑", "unicode")
	table.Put("é", "composed")
	table.Put("e\u0301", "decomposed")
	table.Put("deleted", "remove me")
	table.Delete("deleted")
	table.Put("日本語🔑", "updated")

	for _, entry := range []struct {
		key   string
		value string
	}{{"", "empty"}, {"日本語🔑", "updated"}, {"é", "composed"}, {"e\u0301", "decomposed"}} {
		if got, ok := table.Get(entry.key); !ok || got != entry.value {
			t.Fatalf("Get(%q) = (%q, %t), want (%q, true)", entry.key, got, ok, entry.value)
		}
	}

	want := []string{"", "e\u0301", "é", "日本語🔑"}
	keys := table.Keys()
	slices.Sort(keys)
	if !slices.Equal(keys, want) {
		t.Fatalf("Keys = %q, want %q", keys, want)
	}

	keys[0] = "modified"
	again := table.Keys()
	slices.Sort(again)
	if !slices.Equal(again, want) {
		t.Fatalf("Keys after modifying a returned slice = %q, want %q", again, want)
	}
}

func requireValue(t *testing.T, table *Table[int], key string, want int) {
	t.Helper()
	if got, ok := table.Get(key); !ok || got != want {
		t.Fatalf("Get(%q) = (%d, %t), want (%d, true)", key, got, ok, want)
	}
}

func requireMissing(t *testing.T, table *Table[int], key string) {
	t.Helper()
	if got, ok := table.Get(key); ok || got != 0 {
		t.Fatalf("Get(%q) = (%d, %t), want (0, false)", key, got, ok)
	}
}
