package security

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

var (
	exampleParams = Argon2idParams{
		Time:    1,
		Memory:  64 * 1024,
		Threads: 4,
		KeyLen:  32,
		SaltLen: 16,
	}

	examplePlaintextPassword = "securepassword"
)

func TestNewArgon2idHasher(t *testing.T) {
	Convey("Given valid Argon2id parameters", t, func() {
		params := Argon2idParams{
			Time:    1,
			Memory:  64 * 1024,
			Threads: 4,
			KeyLen:  32,
			SaltLen: 16,
		}

		Convey("When creating a new Argon2idHasher", func() {
			hasher, err := NewArgon2idHasher(params)

			Convey("Then no error should be returned and hasher should not be nil", func() {
				So(err, ShouldBeNil)
				So(hasher, ShouldNotBeNil)
			})
		})
	})

	Convey("Given Argon2id parameters with zero values", t, func() {
		params := Argon2idParams{
			Time:    0,
			Memory:  64 * 1024,
			Threads: 4,
			KeyLen:  32,
			SaltLen: 16,
		}

		Convey("When creating a new Argon2idHasher", func() {
			hasher, err := NewArgon2idHasher(params)

			Convey("Then an error should be returned and hasher should be nil", func() {
				So(err, ShouldEqual, ErrZeroValueParams)
				So(hasher, ShouldBeNil)
			})
		})
	})
}

func TestHash(t *testing.T) {
	Convey("Given a valid Argon2idHasher", t, func() {
		hasher, err := NewArgon2idHasher(exampleParams)
		So(err, ShouldBeNil)

		Convey("When hashing a plaintext password", func() {
			plaintextPassword := "securepassword"
			hash, err := hasher.Hash(plaintextPassword)

			Convey("Then no error should be returned and hash should not be empty", func() {
				So(err, ShouldBeNil)
				So(hash, ShouldNotBeEmpty)
			})
		})
	})
}

func TestVerify(t *testing.T) {
	Convey("Given a valid Argon2idHasher and a hashed password", t, func() {
		hasher, err := NewArgon2idHasher(exampleParams)
		So(err, ShouldBeNil)

		hashedPassword, err := hasher.Hash(examplePlaintextPassword)
		So(err, ShouldBeNil)

		type tc struct {
			name    string
			plain   string
			encoded string
			valid   bool
			err     error
		}

		cases := []tc{
			{
				name:    "correct password",
				plain:   examplePlaintextPassword,
				encoded: hashedPassword,
				valid:   true,
				err:     nil,
			},
			{
				name:    "wrong password",
				plain:   "wrongpassword",
				encoded: hashedPassword,
				valid:   false,
				err:     nil,
			},
			{
				name:    "invalid format",
				plain:   examplePlaintextPassword,
				encoded: "invalid$hash$format",
				valid:   false,
				err:     ErrInvalidEncodedFormat,
			},
			{
				name:    "unsupported algorithm",
				plain:   examplePlaintextPassword,
				encoded: "$argon2i$v=19$m=65536,t=1,p=4$invalidsalt$invalidhash",
				valid:   false,
				err:     ErrUnsupportedAlgorithm,
			},
			{
				name:    "unsupported version",
				plain:   examplePlaintextPassword,
				encoded: "$argon2id$v=16$m=65536,t=1,p=4$invalidsalt$invalidhash",
				valid:   false,
				err:     ErrUnsupportedVersion,
			},
		}

		for _, c := range cases {
			Convey("Case: "+c.name, func() {
				valid, err := hasher.Verify(c.plain, c.encoded)
				So(valid, ShouldEqual, c.valid)
				So(err, ShouldEqual, c.err)
			})
		}
	})
}
