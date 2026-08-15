package refs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	HEADFile = "HEAD"
)

type Refs struct {
	rootPath string
}

func NewRefs(rootPath string) *Refs {
	return &Refs{rootPath: rootPath}
}

func (r *Refs) ReadHead() (string, error) {
	headPath := filepath.Join(r.rootPath, HEADFile)
	content, err := os.ReadFile(headPath)
	if err != nil {
		return "", fmt.Errorf("failed to read HEAD: %w", err)
	}

	headStr := strings.TrimSpace(string(content))
	if strings.HasPrefix(headStr, "ref:") {
		// Symbolic reference - return just the branch name (stripped of "ref: refs/heads/")
		refPath := strings.TrimPrefix(headStr, "ref:")
		refPath = strings.TrimSpace(refPath)
		// Strip "refs/heads/" prefix if present
		if strings.HasPrefix(refPath, "refs/heads/") {
			refPath = strings.TrimPrefix(refPath, "refs/heads/")
		}
		return refPath, nil
	}
	// Detached HEAD - direct commit hash
	return headStr, nil
}

func (r *Refs) ReadHeadCommit() (string, error) {
	headPath := filepath.Join(r.rootPath, HEADFile)
	content, err := os.ReadFile(headPath)
	if err != nil {
		return "", fmt.Errorf("failed to read HEAD: %w", err)
	}

	headStr := strings.TrimSpace(string(content))
	if strings.HasPrefix(headStr, "ref:") {
		// Symbolic reference - resolve to commit hash
		refPath := strings.TrimPrefix(headStr, "ref:")
		refPath = strings.TrimSpace(refPath)
		hash, err := r.ReadRef(refPath)
		if err != nil {
			if err.Error() == "ref not found" {
				return "", nil
			}
			return "", fmt.Errorf("failed to read ref %s: %w", refPath, err)
		}
		return hash, nil
	}
	// Detached HEAD - direct commit hash
	return headStr, nil
}

func (r *Refs) WriteHead(ref string) error {
	headPath := filepath.Join(r.rootPath, HEADFile)
	if err := os.MkdirAll(filepath.Dir(headPath), 0755); err != nil {
		return fmt.Errorf("failed to create HEAD directory: %w", err)
	}
	return os.WriteFile(headPath, []byte(ref), 0644)
}

func (r *Refs) ReadRef(name string) (string, error) {
	refPath := filepath.Join(r.rootPath, name)
	content, err := os.ReadFile(refPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", errors.New("ref not found")
		}
		return "", fmt.Errorf("failed to read ref %s: %w", name, err)
	}
	return strings.TrimSpace(string(content)), nil
}

func (r *Refs) WriteRef(name, hash string) error {
	refPath := filepath.Join(r.rootPath, name)
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return fmt.Errorf("failed to create ref directory: %w", err)
	}
	return os.WriteFile(refPath, []byte(hash), 0644)
}

func (r *Refs) DeleteRef(name string) error {
	refPath := filepath.Join(r.rootPath, name)
	return os.Remove(refPath)
}

func (r *Refs) ListRefs(prefix string) ([]string, error) {
	refDir := filepath.Join(r.rootPath, prefix)
	entries, err := os.ReadDir(refDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list refs: %w", err)
	}

	var refs []string
	for _, entry := range entries {
		if entry.IsDir() {
			subRefs, err := r.ListRefs(filepath.Join(prefix, entry.Name()))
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

func (r *Refs) CreateBranch(name, hash string) error {
	return r.WriteRef(filepath.Join("refs", "heads", name), hash)
}

func (r *Refs) GetBranch(name string) (string, error) {
	return r.ReadRef(filepath.Join("refs", "heads", name))
}

func (r *Refs) ListBranches() ([]string, error) {
	refs, err := r.ListRefs("refs/heads")
	if err != nil {
		return nil, err
	}
	// Extract just branch names
	branches := make([]string, 0, len(refs))
	for _, ref := range refs {
		branches = append(branches, filepath.Base(ref))
	}
	return branches, nil
}

func (r *Refs) CreateTag(name, hash string) error {
	return r.WriteRef(filepath.Join("refs", "tags", name), hash)
}

func (r *Refs) GetTag(name string) (string, error) {
	return r.ReadRef(filepath.Join("refs", "tags", name))
}

func (r *Refs) ListTags() ([]string, error) {
	refs, err := r.ListRefs("refs/tags")
	if err != nil {
		return nil, err
	}
	tags := make([]string, 0, len(refs))
	for _, ref := range refs {
		tags = append(tags, filepath.Base(ref))
	}
	return tags, nil
}
