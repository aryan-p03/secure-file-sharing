package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Argon2idParams struct {
	Time    uint32
	Memory  uint32
	Threads uint8
	KeyLen  uint32
	SaltLen uint32
}

type argon2idHasher struct {
	params Argon2idParams
}

var (
	ErrZeroValueParams      = errors.New("cannot have zero values in Argon2id parameters")
	ErrInvalidEncodedFormat = errors.New("invalid encoded Argon2id hash format")
	ErrUnsupportedAlgorithm = errors.New("unsupported algorithm")
	ErrUnsupportedVersion   = errors.New("unsupported version")
)

// NewArgon2idHasher creates a new argon2idHasher with the given parameters
func NewArgon2idHasher(params Argon2idParams) (*argon2idHasher, error) {
	if params.Time == 0 || params.Memory == 0 || params.Threads == 0 || params.KeyLen == 0 || params.SaltLen == 0 {
		return nil, ErrZeroValueParams
	}
	return &argon2idHasher{params: params}, nil
}

// Hash generates an Argon2id hash for the given plaintext password
func (h *argon2idHasher) Hash(plaintextPassword string) (string, error) {
	salt := make([]byte, h.params.SaltLen)
	_, err := rand.Read(salt)
	if err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(plaintextPassword),
		salt,
		h.params.Time,
		h.params.Memory,
		h.params.Threads,
		h.params.KeyLen,
	)

	encodedHash := fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		h.params.Memory,
		h.params.Time,
		h.params.Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)

	return encodedHash, nil
}

// Verify checks if the given plaintext password matches the stored Argon2id hash
func (h *argon2idHasher) Verify(plaintextPassword, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, ErrInvalidEncodedFormat
	}

	if parts[1] != "argon2id" {
		return false, ErrUnsupportedAlgorithm
	}
	if parts[2] != "v=19" {
		return false, ErrUnsupportedVersion
	}

	var memory, time uint32
	var threads uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		return false, err
	}

	saltBytes, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	derivedHash := argon2.IDKey(
		[]byte(plaintextPassword),
		saltBytes,
		time,
		memory,
		threads,
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(derivedHash, expectedHash) == 1, nil
}
