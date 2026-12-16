package crypt

import (
	"encoding/binary"
	"io"
)

type Encoder struct {
	crypt  Crypt
	writer io.Writer
}

// Create a new encoder that writes to w.
func (c Crypt) NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		crypt:  c,
		writer: w,
	}
}

// Write the contents of b to the conn as encrypted message blocks.
// Returns the number of plaintext bytes consumed from b, not the number written to the writer.
func (w Encoder) Write(b []byte) (int, error) {
	const BLOCK_SIZE = 512

	if len(b) <= BLOCK_SIZE {
		return w.writeBlock(b)
	}

	n, err := w.writeBlock(b[:BLOCK_SIZE])
	if err != nil {
		return n, err
	}

	m, err := w.Write(b[BLOCK_SIZE:])
	return m + n, err
}

func (w Encoder) writeBlock(plaintext []byte) (int, error) {
	block := w.crypt.EncryptAppend(make([]byte, 2), plaintext)
	binary.BigEndian.PutUint16(block, uint16(len(block[2:])))

	if _, err := w.writer.Write(block); err != nil {
		return 0, err
	}
	return len(plaintext), nil
}
