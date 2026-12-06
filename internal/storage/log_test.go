package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

func TestReplayBatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	batch := []engine.Mutation{
		{Kind: engine.MutationSet, Key: "clé \"符\"", Value: "\x00\"raw\""},
		{Kind: engine.MutationSet, Key: "empty"},
		{Kind: engine.MutationDelete, Key: "deleted"},
		{Kind: engine.MutationClear},
	}
	log, err := Open(path, func([]engine.Mutation) { t.Fatal("new log replayed a batch") })
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(batch); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	checkReplay(t, path, [][]engine.Mutation{batch})
}

func TestRepairIncompleteTail(t *testing.T) {
	prefix := []engine.Mutation{{Kind: engine.MutationSet, Key: "keep", Value: "original"}}
	torn := []engine.Mutation{
		{Kind: engine.MutationSet, Key: "never", Value: "visible"},
		{Kind: engine.MutationDelete, Key: "keep"},
	}
	prefixBytes := mustEncode(t, prefix)
	tornBytes := mustEncode(t, torn)
	for _, tc := range []struct {
		name string
		cut  int
	}{
		{"header", headerSize - 1},
		{"payload", headerSize + countSize + mutationHeader + len(torn[0].Key) + len(torn[0].Value)},
		{"checksum", len(tornBytes) - 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "data.db")
			contents := append(bytes.Clone(prefixBytes), tornBytes[:tc.cut]...)
			if err := os.WriteFile(path, contents, 0600); err != nil {
				t.Fatal(err)
			}

			var replayed [][]engine.Mutation
			log, err := Open(path, func(batch []engine.Mutation) { replayed = append(replayed, batch) })
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if log != nil {
					_ = log.Close()
				}
			}()
			if !slices.EqualFunc(replayed, [][]engine.Mutation{prefix}, slices.Equal[[]engine.Mutation]) {
				t.Fatalf("replayed %+v, want prefix only", replayed)
			}
			assertFile(t, path, prefixBytes)

			next := []engine.Mutation{{Kind: engine.MutationSet, Key: "next", Value: "value"}}
			if err := log.Append(next); err != nil {
				t.Fatal(err)
			}
			err = log.Close()
			log = nil
			if err != nil {
				t.Fatal(err)
			}
			assertFile(t, path, append(bytes.Clone(prefixBytes), mustEncode(t, next)...))
			checkReplay(t, path, [][]engine.Mutation{prefix, next})
		})
	}
}

func TestRejectCorruptFrames(t *testing.T) {
	batch := []engine.Mutation{
		{Kind: engine.MutationSet, Key: "key", Value: "value"},
		{Kind: engine.MutationDelete, Key: "other"},
	}
	prefix := mustEncode(t, []engine.Mutation{{Kind: engine.MutationSet, Key: "keep"}})
	secondTag := headerSize + countSize + mutationHeader + len(batch[0].Key) + len(batch[0].Value)
	for _, tc := range []struct {
		name string
		edit func([]byte)
		want string
	}{
		{"checksum", func(b []byte) { b[len(b)-1] ^= 1 }, "frame checksum"},
		{"damaged length", func(b []byte) { b[6] ^= 1 }, "header checksum"},
		{"version", func(b []byte) { b[4]++ }, "unsupported frame version"},
		{"oversized length", func(b []byte) { binary.BigEndian.PutUint32(b[5:], maxPayload+1); fixChecksums(b) }, "payload length"},
		{"invalid tag in second mutation", func(b []byte) { b[secondTag] = 255; fixChecksums(b) }, "mutation tag"},
		{"clear with a key", func(b []byte) { b[secondTag] = tagClear; fixChecksums(b) }, "clear contains a key or value"},
		{"invalid key length", func(b []byte) { binary.BigEndian.PutUint32(b[secondTag+1:], ^uint32(0)); fixChecksums(b) }, "key or value length"},
		{"oversized count", func(b []byte) { binary.BigEndian.PutUint32(b[headerSize:], maxMutations+1); fixChecksums(b) }, "mutation count"},
		{"trailing payload", func(b []byte) { binary.BigEndian.PutUint32(b[headerSize:], 1); fixChecksums(b) }, "trailing bytes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := mustEncode(t, batch)
			tc.edit(frame)
			path := filepath.Join(t.TempDir(), "data.db")
			contents := append(bytes.Clone(prefix), frame...)
			if err := os.WriteFile(path, contents, 0600); err != nil {
				t.Fatal(err)
			}
			var batches int
			log, err := Open(path, func([]engine.Mutation) { batches++ })
			if log != nil {
				_ = log.Close()
				t.Fatal("opened a corrupt log")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) || batches != 1 {
				t.Fatalf("Open = %v, replayed %d batches, want %q error and intact prefix only", err, batches, tc.want)
			}
			assertFile(t, path, contents)
		})
	}
}

func TestAppendFailuresStopEngineCommit(t *testing.T) {
	failure := errors.New("injected I/O failure")
	for _, tc := range []struct {
		name  string
		file  failingFile
		want  error
		syncs int
	}{
		{name: "write", file: failingFile{writeErr: failure}, want: failure},
		{name: "short write", file: failingFile{short: true}, want: io.ErrShortWrite},
		{name: "sync", file: failingFile{syncErr: failure}, want: failure, syncs: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := &Log{file: &tc.file}
			db := engine.New(log.Append)
			db.Replay([]engine.Mutation{{Kind: engine.MutationSet, Key: "key", Value: "old"}})
			if err := db.SetMany([]engine.Pair{{Key: "key", Value: "new"}, {Key: "other", Value: "added"}}); !errors.Is(err, tc.want) {
				t.Fatalf("SetMany = %v, want %v", err, tc.want)
			}
			if value, found, _ := db.Get("key"); !found || value != "old" || db.Exists("other") {
				t.Fatalf("failed batch changed the index, key = %q (present=%t)", value, found)
			}
			if deleted, err := db.Delete("key"); deleted || !errors.Is(err, tc.want) {
				t.Fatalf("Delete after log failure = (%t, %v)", deleted, err)
			}
			if tc.file.writes != 1 || tc.file.syncs != tc.syncs {
				t.Fatalf("writes = %d, syncs = %d", tc.file.writes, tc.file.syncs)
			}
		})
	}
}

type failingFile struct {
	writeErr, syncErr error
	short             bool
	writes, syncs     int
}

func (f *failingFile) Write(p []byte) (int, error) {
	f.writes++
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	if f.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}

func (f *failingFile) Sync() error {
	f.syncs++
	return f.syncErr
}

func (f *failingFile) Close() error { return nil }

func mustEncode(t *testing.T, batch []engine.Mutation) []byte {
	t.Helper()
	frame, err := encodeFrame(batch)
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

func fixChecksums(b []byte) {
	binary.BigEndian.PutUint32(b[headerDataSize:], crc32.ChecksumIEEE(b[:headerDataSize]))
	binary.BigEndian.PutUint32(b[len(b)-checksumSize:], crc32.ChecksumIEEE(b[:len(b)-checksumSize]))
}

func assertFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("file = %x (%v), want %x", got, err, want)
	}
}

func checkReplay(t *testing.T, path string, want [][]engine.Mutation) {
	t.Helper()
	var replayed [][]engine.Mutation
	log, err := Open(path, func(batch []engine.Mutation) { replayed = append(replayed, batch) })
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(replayed, want, slices.Equal[[]engine.Mutation]) {
		t.Fatalf("replayed %+v, want %+v", replayed, want)
	}
}

func TestBatchFrameLimitsRejectBeforeIO(t *testing.T) {
	file := &failingFile{}
	log := &Log{file: file}
	tooMany := make([]engine.Mutation, maxMutations+1)
	tooLarge := []engine.Mutation{{Kind: engine.MutationSet, Key: "key", Value: strings.Repeat("x", maxPayload)}}
	for _, batch := range [][]engine.Mutation{tooMany, tooLarge} {
		if err := log.Append(batch); !errors.Is(err, engine.ErrBatchTooLarge) {
			t.Fatalf("Append = %v, want batch size rejection", err)
		}
	}
	if file.writes != 0 || file.syncs != 0 {
		t.Fatal("a rejected batch reached the file")
	}
	if err := log.Append([]engine.Mutation{{Kind: engine.MutationSet, Key: "key"}}); err != nil {
		t.Fatal(err)
	}
	if file.writes != 1 || file.syncs != 1 {
		t.Fatalf("after valid append: writes = %d, syncs = %d", file.writes, file.syncs)
	}
}

func TestMalformedTypedFrameDoesNotPartiallyReplay(t *testing.T) {
	valid := []engine.Mutation{
		{Kind: engine.MutationSet, Key: "first"},
		{Kind: engine.MutationPutEntry, Key: "h", Entry: &engine.Entry{
			Kind: engine.HashKind, Deadline: 10, Fields: []engine.Pair{{Key: "a"}, {Key: "b"}},
		}},
	}
	const typedBody = headerSize + countSize + 2*mutationHeader + len("first") + len("h")
	for _, tc := range []struct {
		name string
		edit func([]byte)
	}{
		{"kind", func(b []byte) { b[typedBody] = 255 }},
		{"deadline", func(b []byte) { b[typedBody+1] = 255 }},
		{"count", func(b []byte) { binary.BigEndian.PutUint32(b[typedBody+entryHeader:], ^uint32(0)) }},
		{"duplicate field", func(b []byte) { b[len(b)-checksumSize-5] = 'a' }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := mustEncode(t, valid)
			tc.edit(frame)
			fixChecksums(frame)
			path := filepath.Join(t.TempDir(), "data.db")
			if err := os.WriteFile(path, frame, 0600); err != nil {
				t.Fatal(err)
			}
			log, err := Open(path, func([]engine.Mutation) { t.Error("malformed batch reached replay") })
			if log != nil {
				_ = log.Close()
			}
			if !errors.Is(err, errInvalidEntry) {
				t.Fatalf("Open = %v, want invalid typed entry", err)
			}
			assertFile(t, path, frame)
		})
	}
}
