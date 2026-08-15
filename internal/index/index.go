package index

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
)

type IndexEntry struct {
	Path string
	Hash string
	Mode string
}

type Index struct {
	Entries []IndexEntry
}

func NewIndex() *Index {
	return &Index{Entries: []IndexEntry{}}
}

func LoadIndex(path string) (*Index, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewIndex(), nil
		}
		return nil, fmt.Errorf("failed to open index: %w", err)
	}
	defer file.Close()

	// Check if file is empty
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat index: %w", err)
	}
	if info.Size() == 0 {
		return NewIndex(), nil
	}

	var index Index
	decoder := gob.NewDecoder(file)
	if err := decoder.Decode(&index); err != nil {
		return nil, fmt.Errorf("failed to decode index: %w", err)
	}

	return &index, nil
}

func (i *Index) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create index directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create index file: %w", err)
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)
	if err := encoder.Encode(i); err != nil {
		return fmt.Errorf("failed to encode index: %w", err)
	}

	return nil
}

func (i *Index) Add(path, hash, mode string) {
	// Remove existing entry if present
	for idx, entry := range i.Entries {
		if entry.Path == path {
			i.Entries = append(i.Entries[:idx], i.Entries[idx+1:]...)
			break
		}
	}
	i.Entries = append(i.Entries, IndexEntry{
		Path: path,
		Hash: hash,
		Mode: mode,
	})
}

func (i *Index) Remove(path string) {
	for idx, entry := range i.Entries {
		if entry.Path == path {
			i.Entries = append(i.Entries[:idx], i.Entries[idx+1:]...)
			break
		}
	}
}

func (i *Index) Get(path string) (IndexEntry, bool) {
	for _, entry := range i.Entries {
		if entry.Path == path {
			return entry, true
		}
	}
	return IndexEntry{}, false
}

func (i *Index) Clear() {
	i.Entries = []IndexEntry{}
}

func (i *Index) GroupByDirectory() map[string][]IndexEntry {
	groups := make(map[string][]IndexEntry)
	for _, entry := range i.Entries {
		dir := filepath.Dir(entry.Path)
		groups[dir] = append(groups[dir], entry)
	}
	return groups
}
