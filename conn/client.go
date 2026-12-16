package conn

import (
	"errors"
	"io"

	"github.com/binarysoupdev/cryptool/crypt"
)

// Encrypt the client side of the connection using the given password.
// The other side should call EncryptHost with the same password.
//
// Note: the password is provided as a function to let calling code decide how it should be collected.
func EncryptClient(conn io.ReadWriter, password func() string) (Conn, error) {
	challenge := make([]byte, crypt.SALT_SIZE+CHALLENGE_SIZE)
	if _, err := io.ReadFull(conn, challenge); err != nil {
		return Conn{}, err
	}

	c := crypt.LoadFromPassword(password(), challenge[:crypt.SALT_SIZE])
	conn.Write(c.Encrypt(challenge[crypt.SALT_SIZE:]))

	res := []byte{0}
	if _, err := conn.Read(res); err != nil {
		return Conn{}, err
	}

	if res[0] != 0 { // FAIL
		return Conn{}, errors.New("authentication failed")
	}
	return New(conn, c), nil
}
