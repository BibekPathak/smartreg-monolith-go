package storage

import (
	"encoding/json"
	"io"
)

type ResourceObject struct {
	FileName string
	Meta     StorageObjectMeta
	Reader   io.Reader
}

func (r *ResourceObject) GetMetaStr() (string, error) {
	b, err := json.Marshal(r.Meta)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func (r *ResourceObject) GetFileBytes() ([]byte, error) {
	b, err := io.ReadAll(r.Reader)
	if err != nil {
		return nil, err
	}

	return b, nil
}
