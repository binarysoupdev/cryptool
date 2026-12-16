package crypt_test

import (
	"bytes"
	"encoding/json"
	"io"
	"math/rand"
	"testing"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeDecodeWithCorrectKey(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 1000)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))

	buffer := &bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	//-- act
	_, err := c.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = io.ReadFull(c.NewDecoder(buffer), b)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, BYTES, b)
}

func TestEncodeDecodeWithIncorrectKeyReturnsError(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 1000)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))

	buffer := &bytes.Buffer{}
	c1, _ := crypt.NewFromPassword("Password123!")
	c2, _ := crypt.NewFromPassword("Password123!x")

	//-- act
	_, err := c1.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = io.ReadFull(c2.NewDecoder(buffer), b)

	//-- assert
	require.ErrorContains(t, err, "message authentication failed")
}

func TestEncodeDecodeWithPartialDecode(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 1000)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, 100)

	buffer := &bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	//-- act
	_, err := c.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = io.ReadFull(c.NewDecoder(buffer), b)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, BYTES[:len(b)], b)
}

func TestEncodeDecodeWithJSON(t *testing.T) {
	type Data struct {
		Foo string `json:"foo"`
	}

	//-- arrange
	buffer := &bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	DATA := Data{Foo: "bar"}
	var res Data

	//-- act
	err := json.NewEncoder(c.NewEncoder(buffer)).Encode(DATA)
	require.NoError(t, err)

	err = json.NewDecoder(c.NewDecoder(buffer)).Decode(&res)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, DATA, res)
}
