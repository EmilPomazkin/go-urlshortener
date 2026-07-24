package ports

type IdGenerate interface {
	GenerateID(string) string
}
