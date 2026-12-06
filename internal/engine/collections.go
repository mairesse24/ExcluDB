package engine

import (
	"slices"
	"strings"
)

func findField(fields []Pair, field string) (int, bool) {
	return slices.BinarySearchFunc(fields, field, func(pair Pair, field string) int {
		return strings.Compare(pair.Key, field)
	})
}

func (e *Engine) HSet(key, field, value string) (bool, error) {
	entry, _, err := e.lookupKind(key, HashKind)
	if err != nil {
		return false, err
	}
	entry.Kind = HashKind
	entry.Fields = slices.Clone(entry.Fields)
	i, exists := findField(entry.Fields, field)
	pair := Pair{Key: field, Value: value}
	if exists {
		entry.Fields[i] = pair
	} else {
		entry.Fields = slices.Insert(entry.Fields, i, pair)
	}
	err = e.putEntry(key, entry)
	return !exists && err == nil, err
}

func (e *Engine) HGet(key, field string) (string, error) {
	entry, _, err := e.lookupKind(key, HashKind)
	if i, found := findField(entry.Fields, field); found {
		return entry.Fields[i].Value, nil
	}
	return "", err
}

func (e *Engine) HGetAll(key string) ([]Pair, error) {
	entry, _, err := e.lookupKind(key, HashKind)
	return slices.Clone(entry.Fields), err
}

func (e *Engine) Push(key, item string, left bool) (int, error) {
	entry, _, err := e.lookupKind(key, ListKind)
	if err != nil {
		return 0, err
	}
	items := make([]string, len(entry.Items)+1)
	if left {
		items[0] = item
		copy(items[1:], entry.Items)
	} else {
		copy(items, entry.Items)
		items[len(items)-1] = item
	}
	entry.Kind = ListKind
	entry.Items = items
	return len(items), e.putEntry(key, entry)
}

func (e *Engine) LRange(key string, start, end int64) ([]string, error) {
	entry, found, err := e.lookupKind(key, ListKind)
	if !found {
		return nil, err
	}
	n := int64(len(entry.Items))
	if start < 0 {
		start += n
	}
	if end < 0 {
		end += n
	}
	start, end = max(start, 0), min(end, n-1)
	if start > end {
		return nil, nil
	}
	return slices.Clone(entry.Items[start : end+1]), nil
}

func (e *Engine) LPop(key string) (string, error) {
	entry, found, err := e.lookupKind(key, ListKind)
	if !found {
		return "", err
	}
	item := entry.Items[0]
	if len(entry.Items) == 1 {
		return item, e.commit(Mutation{Kind: MutationDelete, Key: key})
	}
	entry.Items = slices.Clone(entry.Items[1:])
	return item, e.putEntry(key, entry)
}
