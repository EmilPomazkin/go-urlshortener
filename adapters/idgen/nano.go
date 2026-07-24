package idgen

import gonanoid "github.com/matoous/go-nanoid/v2"

type idNano struct{}

func NewIdNano() *idNano {
	return &idNano{}
}

func (i *idNano) GenerateID(url string) string {
	id := gonanoid.Must(10)
	return id
}
