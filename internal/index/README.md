# In-memory index

Use `index.New[V]()` or a zero-value `index.Table[V]` with string keys and values of type `V`. `Get` reports whether the key exists, including when the stored value is the zero value. `Delete` reports whether it removed an entry. Empty strings and Unicode strings are valid keys. Key identity uses exact string bytes. `Keys` returns an independent slice in unspecified order. Sort the slice in the caller for ordered scans.

The table stores a slice of bucket heads and a singly linked chain for each bucket. It computes a deterministic 64-bit FNV-1a hash and uses the full string to distinguish colliding keys. Each live key appears once. Overwriting a key preserves the count and capacity. The first insertion allocates 16 buckets. A new key that would push the load factor above 0.75 doubles the bucket count and relinks entries using their cached hashes.

For bounded-length keys and a well-distributed hash, `Get` and `Delete` take expected O(1) time, and `Put` takes expected amortized O(1) time. A chain can take O(n) to scan in the worst case. Hashing takes O(key bytes), and equality checks can also depend on key length. `Len` takes O(1). `Keys` takes O(b + n) time and O(n) result space, where `b` is the bucket count and `n` is the live key count. A resize takes O(b + n) time.

The table retains its bucket capacity after deletions. When implementing `FLUSHDB`, replace the table to release that capacity. `Put` and `Get` copy values using ordinary Go assignment. Callers that need isolation must clone any mutable data referenced by a value. Callers own synchronization for concurrent access involving writes and must avoid copying a table after first use. The deterministic hash can be targeted with deliberately colliding keys.
