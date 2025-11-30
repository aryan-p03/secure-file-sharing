package domain

//go:generate mockgen -package=mocks -destination=../mocks/hasher_mock.go secure-file-sharing/backend/internal/domain Hasher

type Hasher interface {
	Hash(plaintextPassword string) (string, error)
	Verify(plaintextPassword, encodedHash string) (bool, error)
}
