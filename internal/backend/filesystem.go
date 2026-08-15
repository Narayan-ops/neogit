package backend

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zlib"
)

type FilesystemBackend struct {
	rootPath string
}

func NewFilesystemBackend(rootPath string) *FilesystemBackend {
	return &FilesystemBackend{rootPath: rootPath}
}

func (fs *FilesystemBackend) WriteObject(hash string, data []byte) error {
	dir := filepath.Join(fs.rootPath, "objects", hash[:2])
	file := filepath.Join(dir, hash[2:])

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create object directory: %w", err)
	}

	compressed, err := zlibCompress(data)
	if err != nil {
		return fmt.Errorf("failed to compress data: %w", err)
	}

	return os.WriteFile(file, compressed, 0444)
}

func (fs *FilesystemBackend) ReadObject(hash string) ([]byte, error) {
	file := filepath.Join(fs.rootPath, "objects", hash[:2], hash[2:])
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return zlibDecompress(raw)
}

func (fs *FilesystemBackend) ObjectExists(hash string) bool {
	file := filepath.Join(fs.rootPath, "objects", hash[:2], hash[2:])
	_, err := os.Stat(file)
	return err == nil
}

func (fs *FilesystemBackend) WriteRef(name, hash string) error {
	refPath := filepath.Join(fs.rootPath, name)
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return fmt.Errorf("failed to create ref directory: %w", err)
	}
	return os.WriteFile(refPath, []byte(hash), 0644)
}

func (fs *FilesystemBackend) ReadRef(name string) (string, error) {
	refPath := filepath.Join(fs.rootPath, name)
	content, err := os.ReadFile(refPath)
	if err != nil {
		return "", fmt.Errorf("failed to read ref %s: %w", name, err)
	}
	return strings.TrimSpace(string(content)), nil
}

func (fs *FilesystemBackend) DeleteRef(name string) error {
	refPath := filepath.Join(fs.rootPath, name)
	return os.Remove(refPath)
}

func (fs *FilesystemBackend) ListRefs(prefix string) ([]string, error) {
	refDir := filepath.Join(fs.rootPath, prefix)
	entries, err := os.ReadDir(refDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list refs: %w", err)
	}

	var refs []string
	for _, entry := range entries {
		if entry.IsDir() {
			subRefs, err := fs.ListRefs(filepath.Join(prefix, entry.Name()))
			if err != nil {
				continue
			}
			refs = append(refs, subRefs...)
		} else {
			refs = append(refs, filepath.Join(prefix, entry.Name()))
		}
	}
	return refs, nil
}

func (fs *FilesystemBackend) Close() error {
	// No cleanup needed for filesystem backend
	return nil
}

func zlibCompress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zlibDecompress(data []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
