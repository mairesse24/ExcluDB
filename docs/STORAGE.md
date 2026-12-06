# ExcluDB storage format v1

The CLI opens or creates `data.db` in its working directory before reading commands. One process owns the file for the session. The log has no interprocess locking. Use a separate working directory for each database.

## Frame layout

All integers are unsigned big-endian. A file is a sequence of frames, with no global header. An empty file represents an empty database.

| Field | Bytes | Meaning |
| --- | ---: | --- |
| Magic | 4 | ASCII `EXDB` |
| Version | 1 | `1` |
| Payload length | 4 | Payload byte count, up to 16 MiB |
| Header CRC | 4 | IEEE CRC32 of the preceding 9 bytes |
| Payload | Variable | Mutation count and mutations described below |
| Frame CRC | 4 | IEEE CRC32 of the entire 13-byte header followed by the payload |

The maximum complete frame is 16,777,233 bytes. The header checksum protects the length before recovery uses it to allocate or decide a frame was interrupted.

The payload begins with a four-byte mutation count (1–65,536). For each mutation, in order:

| Field | Bytes | Meaning |
| --- | ---: | --- |
| Tag | 1 | `1` for string SET, `2` for DEL, `3` for clear, `4` for a typed snapshot |
| Key length | 4 | Number of key bytes, positive for SET, DEL, and typed snapshots, and zero for clear |
| Value length | 4 | Number of value bytes, zero for DEL and clear |
| Key | Variable | Raw key bytes |
| Value | Variable | Raw value bytes, including an empty SET value |

The payload must end at the last mutation's final byte. The original version 1 SET, DEL, and clear layouts remain readable. Older releases reject tag 4.

A tag 4 value contains a one-byte kind (`1` string, `2` hash, `3` list), then eight bytes for the signed big-endian absolute Unix nanosecond deadline. Zero means no deadline. Negative deadlines are invalid. The remaining bytes are:

| Kind | Data |
| --- | --- |
| String | Raw string bytes, including empty |
| Hash | Four-byte positive field count, followed by length-prefixed field and value strings in strictly increasing bytewise field order |
| List | Four-byte positive item count, followed by length-prefixed item strings in list order |

Each length-prefixed string begins with a four-byte length in bytes. Typed values must consume the record exactly. Decoding checks counts against available bytes before allocating. Updating a collection writes its complete new snapshot, so write cost and log growth scale with collection size. A pop removing the final item writes DEL. The existing frame limit also bounds each snapshot. A nonempty COMMIT uses the same frame format, with an optional clear marker followed by the final mutations in bytewise key order. Replay validates the entire frame before applying any part of the commit.

## Durability and recovery

Each mutating command appends one complete frame and syncs the file before updating the index and replying. MSET writes its pairs in supplied order in one frame. FLUSHDB writes a clear marker and leaves historical frames intact. A missing DEL leaves the file untouched. A write, short write, or sync failure ends the session without acknowledging or publishing that mutation in the index. An uncertain failure can leave a complete frame behind, which will be replayed if valid on restart. The process does not automatically retry such a write.

Replay verifies the header, complete frame checksum, and all mutations before it passes a batch to the engine. Batches replay in order and later writes win. A structurally recognizable incomplete tail is truncated to the last valid frame boundary and that repair is synced before input is accepted. Invalid complete headers or frames, unsupported versions, and malformed batches are fatal and are preserved on disk for diagnosis. Startup failures produce diagnostics on stderr.

The process syncs the file, including its contents after a repair. It does not sync the parent directory after initial creation, so a crash or power loss can lose a newly created directory entry even if the first write was acknowledged. Process-restart tests exercise kill and replay, not machine power loss.
