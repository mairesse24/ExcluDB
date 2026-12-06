// Package index provides the in-memory key index for ExcluDB.
package index

const (
	// The bucket count starts as a multiple of loadFactorDenominator and doubles on growth.
	initialBuckets        = 16
	loadFactorDenominator = 4 // Reserve one quarter of the buckets at the growth threshold.
)

// Table stores values by string key using separate chaining.
// The zero value is ready to use. A Table must not be copied after first use.
// Callers must synchronize access when any goroutine modifies the table.
type Table[V any] struct {
	buckets []*node[V]
	size    int
}

type node[V any] struct {
	key   string
	hash  uint64
	value V
	next  *node[V]
}

// New returns an empty table.
func New[V any]() *Table[V] {
	return &Table[V]{}
}

// Put inserts or replaces the value associated with key.
func (t *Table[V]) Put(key string, value V) {
	if len(t.buckets) == 0 {
		t.buckets = make([]*node[V], initialBuckets)
	}
	hash := hashKey(key)
	bucket := bucketIndex(hash, len(t.buckets))
	for entry := t.buckets[bucket]; entry != nil; entry = entry.next {
		if entry.hash == hash && entry.key == key {
			entry.value = value
			return
		}
	}
	if t.size >= len(t.buckets)-len(t.buckets)/loadFactorDenominator {
		t.grow()
		bucket = bucketIndex(hash, len(t.buckets))
	}
	t.buckets[bucket] = &node[V]{key: key, hash: hash, value: value, next: t.buckets[bucket]}
	t.size++
}

// Get returns the value associated with key and whether the key exists.
func (t *Table[V]) Get(key string) (V, bool) {
	if len(t.buckets) != 0 {
		hash := hashKey(key)
		for entry := t.buckets[bucketIndex(hash, len(t.buckets))]; entry != nil; entry = entry.next {
			if entry.hash == hash && entry.key == key {
				return entry.value, true
			}
		}
	}
	var zero V
	return zero, false
}

// Delete removes key and reports whether it existed.
func (t *Table[V]) Delete(key string) bool {
	if len(t.buckets) == 0 {
		return false
	}
	hash := hashKey(key)
	link := &t.buckets[bucketIndex(hash, len(t.buckets))]
	for *link != nil {
		entry := *link
		if entry.hash == hash && entry.key == key {
			*link = entry.next
			t.size--
			return true
		}
		link = &entry.next
	}
	return false
}

// Len returns the number of live keys.
func (t *Table[V]) Len() int {
	return t.size
}

// Keys returns a new slice of live keys in unspecified order.
func (t *Table[V]) Keys() []string {
	keys := make([]string, 0, t.size)
	for _, head := range t.buckets {
		for entry := head; entry != nil; entry = entry.next {
			keys = append(keys, entry.key)
		}
	}
	return keys
}

// grow relinks existing nodes using their cached hashes, preserving size.
func (t *Table[V]) grow() {
	buckets := make([]*node[V], 2*len(t.buckets))
	for _, head := range t.buckets {
		for entry := head; entry != nil; {
			next := entry.next
			bucket := bucketIndex(entry.hash, len(buckets))
			entry.next = buckets[bucket]
			buckets[bucket] = entry
			entry = next
		}
	}
	t.buckets = buckets
}

func bucketIndex(hash uint64, count int) int {
	return int(hash % uint64(count))
}

// hashKey implements 64-bit FNV-1a over the raw bytes of a string.
func hashKey(key string) uint64 {
	const offset uint64 = 14695981039346656037
	const prime uint64 = 1099511628211

	hash := offset
	for i := 0; i < len(key); i++ {
		hash ^= uint64(key[i])
		hash *= prime
	}
	return hash
}
