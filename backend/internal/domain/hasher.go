package domain

//go:generate mockgen -source=hasher.go -destination=../mocks/domain/hasher_mock.go -package=domainmocks

type Hasher interface {
	Hash(plaintextPassword string) (string, error)
	Verify(plaintextPassword, encodedHash string) (bool, error)
}
