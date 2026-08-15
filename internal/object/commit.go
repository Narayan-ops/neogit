package object

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"time"
)

type Commit struct {
	TreeHash    string
	Parent      string
	MergeParent string // Second parent for merge commits
	Author      string
	Email       string
	Time        int64
	Message     string
}

func (c *Commit) Type() ObjectType {
	return CommitObject
}

func (c *Commit) Serialize() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	err := encoder.Encode(c)
	if err != nil {
		return nil, fmt.Errorf("failed to encode commit: %w", err)
	}
	return buf.Bytes(), nil
}

func DeserializeCommit(data []byte) (*Commit, error) {
	var commit Commit
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	err := decoder.Decode(&commit)
	if err != nil {
		return nil, fmt.Errorf("failed to decode commit: %w", err)
	}
	return &commit, nil
}

func NewCommit(treeHash, parent, author, email, message string) *Commit {
	return &Commit{
		TreeHash: treeHash,
		Parent:   parent,
		Author:   author,
		Email:    email,
		Time:     time.Now().Unix(),
		Message:  message,
	}
}
