package conn_test

import (
	"bytes"
	"io"
	"math/rand"
	"testing"

	"github.com/binarysoupdev/cryptool/conn"
	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/stretchr/testify/assert"
)

type Conn struct {
	io.Reader
	io.Writer
}

func NewPipeConnection() (Conn, Conn) {
	r1, w1 := io.Pipe()
	r2, w2 := io.Pipe()
	return Conn{r1, w2}, Conn{r2, w1}
}

//=======================================================

func TestConnReadWrite(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 100)
	rand.New(rand.NewSource(0)).Read(BYTES)

	crypt, _ := crypt.NewFromPassword("Password123!")
	buffer := &bytes.Buffer{}

	host := conn.New(buffer, crypt)
	client := conn.New(buffer, crypt)

	//-- act
	host.Write(BYTES)

	res := make([]byte, len(BYTES))
	io.ReadFull(client, res)

	//-- assert
	assert.Equal(t, BYTES, res)
}

func TestEncryptConnWithSamePassword(t *testing.T) {
	//-- arrange
	PASSWORD := func() string { return "Password123!" }

	host, client := NewPipeConnection()
	sync := make(chan error)

	//-- act
	go func() {
		_, err := conn.EncryptHost(host, PASSWORD)
		sync <- err
	}()

	_, clientErr := conn.EncryptClient(client, PASSWORD)
	hostErr := <-sync

	//-- assert
	assert.NoError(t, hostErr)
	assert.NoError(t, clientErr)
}

func TestEncryptConnWithDifferentPasswords(t *testing.T) {
	//-- arrange
	PASSWORD1 := func() string { return "Password123!" }
	PASSWORD2 := func() string { return "Password123!X" }

	host, client := NewPipeConnection()
	sync := make(chan error)

	//-- act
	go func() {
		_, err := conn.EncryptHost(host, PASSWORD1)
		sync <- err
	}()

	_, clientErr := conn.EncryptClient(client, PASSWORD2)
	hostErr := <-sync

	//-- assert
	assert.ErrorContains(t, hostErr, "message authentication failed")
	assert.ErrorContains(t, clientErr, "authentication failed")
}
