package idgen

import (
	"encoding/base64"
	"hash"
)

type idFNV struct {
	hasher hash.Hash64
}

func NewFNVIdGenerator(hasher hash.Hash64) *idFNV {
	return &idFNV{
		hasher: hasher,
	}
}

func (i *idFNV) GenerateID(url string) string {
	i.hasher.Write([]byte(url))
	hasBytes := i.hasher.Sum(nil)
	i.hasher.Reset()
	encoded := base64.RawStdEncoding.EncodeToString(hasBytes)
	return encoded
}
