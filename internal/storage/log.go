// Package storage persists mutation batches in an append-only local file.
package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

type appendFile interface {
	io.WriteCloser
	Sync() error
}

// Log has a single owner. A failed write or sync disables further appends.
type Log struct {
	file appendFile
	err  error
}

// Open opens or creates path, replays fully validated batches, and repairs an
// incomplete trailing frame. On error the caller must discard replayed state.
func Open(path string, apply func([]engine.Mutation)) (*Log, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	if err := recoverLog(file, apply); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &Log{file: file}, nil
}

// Close releases the file. Each successful append has already been synced.
func (l *Log) Close() error {
	return l.file.Close()
}

// Append records one frame and syncs it before returning success.
func (l *Log) Append(batch []engine.Mutation) error {
	if l.err != nil {
		return l.err
	}
	frame, err := encodeFrame(batch)
	if err != nil {
		return err
	}
	n, err := l.file.Write(frame)
	if err == nil && n != len(frame) {
		err = io.ErrShortWrite
	}
	if err != nil {
		l.err = fmt.Errorf("append frame: %w", err)
		return l.err
	}
	if err := l.file.Sync(); err != nil {
		l.err = fmt.Errorf("sync frame: %w", err)
	}
	return l.err
}

func recoverLog(file *os.File, apply func([]engine.Mutation)) error {
	var offset int64
	for {
		batch, frameSize, err := readFrame(file)
		switch {
		case err == io.EOF:
			return nil
		case err == io.ErrUnexpectedEOF:
			if err := file.Truncate(offset); err != nil {
				return fmt.Errorf("truncate incomplete frame at byte %d: %w", offset, err)
			}
			if err := file.Sync(); err != nil {
				return fmt.Errorf("sync repaired log: %w", err)
			}
			return nil
		case err != nil:
			return fmt.Errorf("read frame at byte %d: %w", offset, err)
		}
		apply(batch)
		offset += int64(frameSize)
	}
}

func readFrame(r io.Reader) ([]engine.Mutation, int, error) {
	var header [headerSize]byte
	n, err := io.ReadFull(r, header[:])
	if err != nil {
		// Only a prefix of a recognizable header is recoverable.
		if n > 0 && string(header[:min(n, len(magic))]) != magic[:min(n, len(magic))] {
			return nil, 0, errors.New("invalid frame magic")
		}
		if n > len(magic) && header[len(magic)] != version {
			return nil, 0, fmt.Errorf("unsupported frame version %d", header[len(magic)])
		}
		return nil, 0, err
	}
	size, err := payloadSize(header[:])
	if err != nil {
		return nil, 0, err
	}

	body := make([]byte, size+checksumSize)
	if _, err := io.ReadFull(r, body); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, 0, err
	}
	payload := body[:size]
	checksum := crc32.Update(crc32.ChecksumIEEE(header[:]), crc32.IEEETable, payload)
	if binary.BigEndian.Uint32(body[size:]) != checksum {
		return nil, 0, errors.New("frame checksum mismatch")
	}
	batch, err := decodeBatch(payload)
	return batch, headerSize + len(body), err
}
