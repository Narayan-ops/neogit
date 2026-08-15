package object

type ObjectType string

const (
	BlobObject   ObjectType = "blob"
	TreeObject   ObjectType = "tree"
	CommitObject ObjectType = "commit"
)

type Object interface {
	Type() ObjectType
	Serialize() ([]byte, error)
}

type Blob struct {
	Content []byte
}

func (b *Blob) Type() ObjectType {
	return BlobObject
}

func (b *Blob) Serialize() ([]byte, error) {
	return b.Content, nil
}

func DeserializeBlob(data []byte) (*Blob, error) {
	return &Blob{Content: data}, nil
}
