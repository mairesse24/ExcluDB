package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

const (
	magic          = "EXDB"
	version        = 1
	headerDataSize = 9
	headerSize     = headerDataSize + 4
	checksumSize   = 4
	countSize      = 4
	mutationHeader = 9
	maxPayload     = 16 << 20
	maxMutations   = 1 << 16

	tagSet      = 1
	tagDelete   = 2
	tagClear    = 3
	tagPutEntry = 4
)

func encodeFrame(batch []engine.Mutation) ([]byte, error) {
	if len(batch) > maxMutations {
		return nil, engine.ErrBatchTooLarge
	}
	if len(batch) == 0 {
		return nil, errors.New("invalid mutation count")
	}
	size := uint64(countSize)
	for _, m := range batch {
		valueSize := uint64(len(m.Value))
		if m.Kind != engine.MutationPutEntry && m.Entry != nil {
			return nil, errInvalidEntry
		}
		switch m.Kind {
		case engine.MutationSet, engine.MutationDelete:
			if m.Key == "" {
				return nil, errors.New("empty mutation key")
			}
			if m.Kind == engine.MutationDelete && m.Value != "" {
				return nil, errors.New("deletion contains a value")
			}
		case engine.MutationClear:
			if m.Key != "" || m.Value != "" {
				return nil, errors.New("clear contains a key or value")
			}
		case engine.MutationPutEntry:
			if m.Key == "" || m.Value != "" {
				return nil, errInvalidEntry
			}
			var err error
			valueSize, err = entrySize(m.Entry)
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("invalid mutation kind %d", m.Kind)
		}
		size += mutationHeader + uint64(len(m.Key)) + valueSize
		if size > maxPayload {
			return nil, engine.ErrBatchTooLarge
		}
	}

	frame := make([]byte, 0, headerSize+int(size)+checksumSize)
	frame = append(frame, magic...)
	frame = append(frame, version)
	frame = binary.BigEndian.AppendUint32(frame, uint32(size))
	frame = binary.BigEndian.AppendUint32(frame, crc32.ChecksumIEEE(frame))
	frame = binary.BigEndian.AppendUint32(frame, uint32(len(batch)))
	for _, m := range batch {
		tag := byte(tagSet)
		switch m.Kind {
		case engine.MutationDelete:
			tag = tagDelete
		case engine.MutationClear:
			tag = tagClear
		case engine.MutationPutEntry:
			tag = tagPutEntry
		}
		frame = append(frame, tag)
		frame = binary.BigEndian.AppendUint32(frame, uint32(len(m.Key)))
		valueLengthOffset := len(frame)
		frame = binary.BigEndian.AppendUint32(frame, 0)
		frame = append(frame, m.Key...)
		valueStart := len(frame)
		if m.Entry != nil {
			frame = appendEntry(frame, m.Entry)
		} else {
			frame = append(frame, m.Value...)
		}
		binary.BigEndian.PutUint32(frame[valueLengthOffset:], uint32(len(frame)-valueStart))
	}
	return binary.BigEndian.AppendUint32(frame, crc32.ChecksumIEEE(frame)), nil
}

func payloadSize(header []byte) (int, error) {
	if string(header[:4]) != magic {
		return 0, errors.New("invalid frame magic")
	}
	if header[4] != version {
		return 0, fmt.Errorf("unsupported frame version %d", header[4])
	}
	if binary.BigEndian.Uint32(header[headerDataSize:]) != crc32.ChecksumIEEE(header[:headerDataSize]) {
		return 0, errors.New("frame header checksum mismatch")
	}
	size := binary.BigEndian.Uint32(header[5:])
	if size < countSize+mutationHeader || size > maxPayload {
		return 0, fmt.Errorf("invalid frame payload length %d", size)
	}
	return int(size), nil
}

func decodeBatch(payload []byte) ([]engine.Mutation, error) {
	count := binary.BigEndian.Uint32(payload)
	payload = payload[countSize:]
	if count == 0 || count > maxMutations || int(count) > len(payload)/mutationHeader {
		return nil, errors.New("invalid mutation count")
	}

	batch := make([]engine.Mutation, 0, int(count))
	for range count {
		if len(payload) < mutationHeader {
			return nil, errors.New("incomplete mutation header")
		}
		tag := payload[0]
		keySize := binary.BigEndian.Uint32(payload[1:])
		valueSize := binary.BigEndian.Uint32(payload[5:])
		payload = payload[mutationHeader:]
		if uint64(keySize)+uint64(valueSize) > uint64(len(payload)) {
			return nil, errors.New("invalid key or value length")
		}

		m := engine.Mutation{Key: string(payload[:keySize])}
		switch tag {
		case tagSet:
			if keySize == 0 {
				return nil, errors.New("empty mutation key")
			}
			m.Kind = engine.MutationSet
		case tagDelete:
			if keySize == 0 {
				return nil, errors.New("empty mutation key")
			}
			if valueSize != 0 {
				return nil, errors.New("deletion contains a value")
			}
			m.Kind = engine.MutationDelete
		case tagClear:
			if keySize != 0 || valueSize != 0 {
				return nil, errors.New("clear contains a key or value")
			}
			m.Kind = engine.MutationClear
		case tagPutEntry:
			if keySize == 0 {
				return nil, errInvalidEntry
			}
			m.Kind = engine.MutationPutEntry
		default:
			return nil, fmt.Errorf("invalid mutation tag %d", tag)
		}
		end := int(keySize) + int(valueSize)
		value := payload[keySize:end]
		if m.Kind == engine.MutationPutEntry {
			var err error
			m.Entry, err = decodeEntry(value)
			if err != nil {
				return nil, err
			}
		} else {
			m.Value = string(value)
		}
		batch = append(batch, m)
		payload = payload[end:]
	}
	if len(payload) != 0 {
		return nil, errors.New("trailing bytes in mutation batch")
	}
	return batch, nil
}
