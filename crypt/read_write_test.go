package crypt_test

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadWriter(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 100)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))
	c, _ := crypt.NewFromPassword("Password123!")

	rw := crypt.NewReadWriter(&bytes.Buffer{}, c)

	//-- act
	_, err := rw.Write(BYTES)
	require.NoError(t, err)

	_, err = rw.Read(b)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, BYTES, b)
}
