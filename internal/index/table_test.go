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
	const entries = 256
	for i := 0; i < entries; i++ {
		table.Put(fmt.Sprintf("key-%d", i), i)
		if i == initialBuckets*3/4-1 {
			table.Put("key-0", 0)
			if table.Len() != i+1 || len(table.buckets) != initialBuckets {
				t.Fatal("overwriting at the load threshold should preserve size and capacity")
			}
		}
	}
	if table.Len() != entries || len(table.buckets) < initialBuckets*4 {
		t.Fatalf("after inserts got %d entries in %d buckets", table.Len(), len(table.buckets))
	}
	for i := 0; i < entries; i++ {
		requireValue(t, table, fmt.Sprintf("key-%d", i), i)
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
