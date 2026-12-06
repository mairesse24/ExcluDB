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

	tagSet    = 1
	tagDelete = 2
)

func encodeFrame(batch []engine.Mutation) ([]byte, error) {
	if len(batch) == 0 || len(batch) > maxMutations {
		return nil, errors.New("invalid mutation count")
	}
	size := uint64(countSize)
	for _, m := range batch {
		if m.Key == "" {
			return nil, errors.New("empty mutation key")
		}
		switch m.Kind {
		case engine.MutationSet:
		case engine.MutationDelete:
			if m.Value != "" {
				return nil, errors.New("deletion contains a value")
			}
		default:
			return nil, fmt.Errorf("invalid mutation kind %d", m.Kind)
		}
		size += mutationHeader + uint64(len(m.Key)) + uint64(len(m.Value))
		if size > maxPayload {
			return nil, errors.New("frame payload exceeds size limit")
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
		if m.Kind == engine.MutationDelete {
			tag = tagDelete
		}
		frame = append(frame, tag)
		frame = binary.BigEndian.AppendUint32(frame, uint32(len(m.Key)))
		frame = binary.BigEndian.AppendUint32(frame, uint32(len(m.Value)))
		frame = append(frame, m.Key...)
		frame = append(frame, m.Value...)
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
	if size < countSize+mutationHeader+1 || size > maxPayload {
		return 0, fmt.Errorf("invalid frame payload length %d", size)
	}
	return int(size), nil
}

func decodeBatch(payload []byte) ([]engine.Mutation, error) {
	count := binary.BigEndian.Uint32(payload)
	payload = payload[countSize:]
	if count == 0 || count > maxMutations || int(count) > len(payload)/(mutationHeader+1) {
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
		if keySize == 0 || uint64(keySize)+uint64(valueSize) > uint64(len(payload)) {
			return nil, errors.New("invalid key or value length")
		}

		var kind engine.MutationKind
		switch tag {
		case tagSet:
			kind = engine.MutationSet
		case tagDelete:
			if valueSize != 0 {
				return nil, errors.New("deletion contains a value")
			}
			kind = engine.MutationDelete
		default:
			return nil, fmt.Errorf("invalid mutation tag %d", tag)
		}
		end := int(keySize) + int(valueSize)
		batch = append(batch, engine.Mutation{
			Kind: kind, Key: string(payload[:keySize]), Value: string(payload[keySize:end]),
		})
		payload = payload[end:]
	}
	if len(payload) != 0 {
		return nil, errors.New("trailing bytes in mutation batch")
	}
	return batch, nil
}
