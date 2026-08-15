package backend

type Backend interface {
	// Object storage
	WriteObject(hash string, data []byte) error
	ReadObject(hash string) ([]byte, error)
	ObjectExists(hash string) bool

	// Reference storage
	WriteRef(name, hash string) error
	ReadRef(name string) (string, error)
	DeleteRef(name string) error
	ListRefs(prefix string) ([]string, error)

	// Close/cleanup
	Close() error
}
