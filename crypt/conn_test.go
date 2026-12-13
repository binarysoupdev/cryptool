package crypt_test

import (
	"bytes"
	"math/rand"
	"net"
	"testing"
	"time"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bufferConn struct {
	bytes.Buffer
}

func (bufferConn) Close() error {
	return nil
}
func (bufferConn) LocalAddr() net.Addr {
	return nil
}
func (bufferConn) RemoteAddr() net.Addr {
	return nil
}
func (bufferConn) SetDeadline(_ time.Time) error {
	return nil
}
func (bufferConn) SetReadDeadline(_ time.Time) error {
	return nil
}
func (bufferConn) SetWriteDeadline(_ time.Time) error {
	return nil
}

//========================================

func TestWriteRead(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 100)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))
	c, _ := crypt.NewFromPassword("Password123!")

	conn := crypt.NewConn(&bufferConn{
		Buffer: bytes.Buffer{},
	}, c)

	//-- act
	_, err := conn.Write(BYTES)
	require.NoError(t, err)

	_, err = conn.Read(b)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, BYTES, b)
}
