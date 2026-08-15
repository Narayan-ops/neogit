package object

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/klauspost/compress/zlib"
)

type ObjectStore struct {
	rootPath string
}

func NewObjectStore(rootPath string) *ObjectStore {
	return &ObjectStore{rootPath: rootPath}
}

func (s *ObjectStore) Write(data []byte) (string, error) {
	hash := sha256Hex(data)
	dir := filepath.Join(s.rootPath, "objects", hash[:2])
	file := filepath.Join(dir, hash[2:])

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create object directory: %w", err)
	}

	compressed, err := zlibCompress(data)
	if err != nil {
		return "", fmt.Errorf("failed to compress data: %w", err)
	}

	if err := os.WriteFile(file, compressed, 0444); err != nil {
		return "", fmt.Errorf("failed to write object: %w", err)
	}

	return hash, nil
}

func (s *ObjectStore) Read(hash string) ([]byte, error) {
	file := filepath.Join(s.rootPath, "objects", hash[:2], hash[2:])
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	decompressed, err := zlibDecompress(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress object: %w", err)
	}

	return decompressed, nil
}

func (s *ObjectStore) Exists(hash string) bool {
	file := filepath.Join(s.rootPath, "objects", hash[:2], hash[2:])
	_, err := os.Stat(file)
	return err == nil
}

func sha256Hex(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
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
