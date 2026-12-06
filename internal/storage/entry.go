package storage

import (
	"encoding/binary"
	"errors"

	"github.com/mairesse24/ExcluDB/internal/engine"
)

const entryHeader = 9

var errInvalidEntry = errors.New("invalid typed entry")

func entrySize(entry *engine.Entry) (uint64, error) {
	if entry == nil || entry.Deadline < 0 {
		return 0, errInvalidEntry
	}
	size := uint64(entryHeader)
	switch entry.Kind {
	case engine.StringKind:
		if len(entry.Fields) != 0 || len(entry.Items) != 0 {
			return 0, errInvalidEntry
		}
		size += uint64(len(entry.Text))
	case engine.HashKind:
		if entry.Text != "" || len(entry.Items) != 0 || len(entry.Fields) == 0 {
			return 0, errInvalidEntry
		}
		size += 4
		for i, pair := range entry.Fields {
			if i > 0 && entry.Fields[i-1].Key >= pair.Key {
				return 0, errInvalidEntry
			}
			size += 8 + uint64(len(pair.Key)) + uint64(len(pair.Value))
			if size > maxPayload {
				return 0, engine.ErrBatchTooLarge
			}
		}
	case engine.ListKind:
		if entry.Text != "" || len(entry.Fields) != 0 || len(entry.Items) == 0 {
			return 0, errInvalidEntry
		}
		size += 4
		for _, item := range entry.Items {
			size += 4 + uint64(len(item))
			if size > maxPayload {
				return 0, engine.ErrBatchTooLarge
			}
		}
	default:
		return 0, errInvalidEntry
	}
	return size, nil
}

func appendEntry(dst []byte, entry *engine.Entry) []byte {
	dst = append(dst, byte(entry.Kind))
	dst = binary.BigEndian.AppendUint64(dst, uint64(entry.Deadline))
	switch entry.Kind {
	case engine.StringKind:
		dst = append(dst, entry.Text...)
	case engine.HashKind:
		dst = binary.BigEndian.AppendUint32(dst, uint32(len(entry.Fields)))
		for _, pair := range entry.Fields {
			dst = appendString(dst, pair.Key)
			dst = appendString(dst, pair.Value)
		}
	case engine.ListKind:
		dst = binary.BigEndian.AppendUint32(dst, uint32(len(entry.Items)))
		for _, item := range entry.Items {
			dst = appendString(dst, item)
		}
	}
	return dst
}

func appendString(dst []byte, value string) []byte {
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(value)))
	return append(dst, value...)
}

func decodeEntry(body []byte) (*engine.Entry, error) {
	if len(body) < entryHeader {
		return nil, errInvalidEntry
	}
	entry := &engine.Entry{
		Kind: engine.EntryKind(body[0]), Deadline: int64(binary.BigEndian.Uint64(body[1:])),
	}
	if entry.Deadline < 0 {
		return nil, errInvalidEntry
	}
	body = body[entryHeader:]
	if entry.Kind == engine.StringKind {
		entry.Text = string(body)
		return entry, nil
	}
	if len(body) < 4 {
		return nil, errInvalidEntry
	}
	count := binary.BigEndian.Uint32(body)
	body = body[4:]
	// Bound allocations by the minimum bytes per element before decoding.
	switch entry.Kind {
	case engine.HashKind:
		if count == 0 || count > uint32(len(body)/8) {
			return nil, errInvalidEntry
		}
		entry.Fields = make([]engine.Pair, 0, count)
		for range count {
			field, ok := readString(&body)
			if !ok || (len(entry.Fields) > 0 && entry.Fields[len(entry.Fields)-1].Key >= field) {
				return nil, errInvalidEntry
			}
			value, ok := readString(&body)
			if !ok {
				return nil, errInvalidEntry
			}
			entry.Fields = append(entry.Fields, engine.Pair{Key: field, Value: value})
		}
	case engine.ListKind:
		if count == 0 || count > uint32(len(body)/4) {
			return nil, errInvalidEntry
		}
		entry.Items = make([]string, 0, count)
		for range count {
			item, ok := readString(&body)
			if !ok {
				return nil, errInvalidEntry
			}
			entry.Items = append(entry.Items, item)
		}
	default:
		return nil, errInvalidEntry
	}
	if len(body) != 0 {
		return nil, errInvalidEntry
	}
	return entry, nil
}

func readString(body *[]byte) (string, bool) {
	if len(*body) < 4 {
		return "", false
	}
	size := binary.BigEndian.Uint32(*body)
	rest := (*body)[4:]
	if size > uint32(len(rest)) {
		return "", false
	}
	*body = rest[size:]
	return string(rest[:size]), true
}
