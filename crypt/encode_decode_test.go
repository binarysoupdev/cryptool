package crypt_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/rand"
	"testing"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type limitBuffer struct {
	Limit int
	Error error

	buffer bytes.Buffer
	count  int
}

func newLimitBuffer(limit int, buf bytes.Buffer) *limitBuffer {
	return &limitBuffer{
		Limit:  limit,
		Error:  errors.New("limit reached"),
		buffer: buf,
	}
}

func (buf *limitBuffer) Read(b []byte) (int, error) {
	if buf.count+len(b) <= buf.Limit {
		buf.count += len(b)
		return buf.buffer.Read(b)
	}

	n, _ := buf.buffer.Read(b[:buf.Limit-buf.count])
	buf.count = buf.Limit
	return n, buf.Error
}

func (buf *limitBuffer) Write(b []byte) (int, error) {
	if buf.count+len(b) <= buf.Limit {
		buf.count += len(b)
		return buf.buffer.Write(b)
	}

	n, _ := buf.buffer.Write(b[:buf.Limit-buf.count])
	buf.count = buf.Limit
	return n, errors.New("limit reached")
}

//========================================

func TestEncodeWhereWriterReturnsErrorReturnsErrorAndBytesWritten(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 100)
	rand.New(rand.NewSource(0)).Read(BYTES)

	w := newLimitBuffer(50, bytes.Buffer{})
	c, _ := crypt.NewFromPassword("Password123!")

	//-- act
	n, res := c.NewEncoder(w).Write(BYTES)

	//-- assert
	require.Equal(t, res, w.Error)
	assert.Equal(t, w.Limit, n)
}

func TestDecodeWhereReaderReturnsErrorReturnsErrorAndBytesRead(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, 100)
	rand.New(rand.NewSource(0)).Read(BYTES)

	buf := bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	_, err := c.NewEncoder(&buf).Write(BYTES)
	require.NoError(t, err)

	r := newLimitBuffer(50, buf)

	//-- act
	n, res := c.NewDecoder(r).Read(BYTES)

	//-- assert
	require.Equal(t, res, r.Error)
	assert.Equal(t, r.Limit, n)
}

func TestEncodeDecodeWithCorrectKey(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, crypt.ENCODER_BLOCK_SIZE*1.5)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))

	buffer := &bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	//-- act
	_, err := c.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = c.NewDecoder(buffer).Read(b)
	require.NoError(t, err)

	//-- assert
	assert.Equal(t, BYTES, b)
}

func TestEncodeDecodeWithIncorrectKeyReturnsError(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, crypt.ENCODER_BLOCK_SIZE*1.5)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, len(BYTES))

	buffer := &bytes.Buffer{}
	c1, _ := crypt.NewFromPassword("Password123!")
	c2, _ := crypt.NewFromPassword("Password123!x")

	//-- act
	_, err := c1.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = c2.NewDecoder(buffer).Read(b)

	//-- assert
	require.ErrorContains(t, err, "message authentication failed")
}

func TestEncodeDecodeWithPartialDecode(t *testing.T) {
	//-- arrange
	BYTES := make([]byte, crypt.ENCODER_BLOCK_SIZE*1.5)
	rand.New(rand.NewSource(0)).Read(BYTES)

	b := make([]byte, crypt.ENCODER_BLOCK_SIZE/2)

	buffer := &bytes.Buffer{}
	c, _ := crypt.NewFromPassword("Password123!")

	//-- act
	_, err := c.NewEncoder(buffer).Write(BYTES)
	require.NoError(t, err)

	_, err = c.NewDecoder(buffer).Read(b)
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
