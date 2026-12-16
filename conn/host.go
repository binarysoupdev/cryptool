package conn

import (
	"crypto/rand"
	"io"

	"github.com/binarysoupdev/cryptool/crypt"
)

const CHALLENGE_SIZE = 256

// Encrypt the host side of the connection using the given password.
// The other side should call EncryptClient with the same password.
//
// Note: the password is provided as a function to let calling code decide how it should be collected.
func EncryptHost(conn io.ReadWriter, password func() string) (Conn, error) {
	c, salt := crypt.NewFromPassword(password())

	challenge := append(salt, make([]byte, CHALLENGE_SIZE)...)
	rand.Read(challenge[crypt.SALT_SIZE:])
	conn.Write(challenge)

	if err := validateChallenge(conn, c); err != nil {
		conn.Write([]byte{1}) // FAIL
		return Conn{}, err
	} else {
		conn.Write([]byte{0}) // SUCCESS
		return New(conn, c), nil
	}
}

func validateChallenge(conn io.Reader, crypt crypt.Crypt) error {
	const ENCRYPTED_CHALLENGE_SIZE = 284

	ciphertext := make([]byte, ENCRYPTED_CHALLENGE_SIZE)
	if _, err := io.ReadFull(conn, ciphertext); err != nil {
		return err
	}

	_, err := crypt.Decrypt(ciphertext)
	return err
}
