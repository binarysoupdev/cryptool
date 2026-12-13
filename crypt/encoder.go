package crypt

import (
	"encoding/binary"
	"io"
)

const ENCODER_BLOCK_SIZE = 1024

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

// Encrypts and writes the contents of b to the writer.
// Returns the number of actual bytes written after encoding, which may exceed the length of b.
func (w Encoder) Encode(b []byte) (int, error) {
	if len(b) <= ENCODER_BLOCK_SIZE {
		return w.writeBlock(b)
	}

	n, err := w.writeBlock(b[:ENCODER_BLOCK_SIZE])
	if err != nil {
		return n, err
	}

	m, err := w.Encode(b[ENCODER_BLOCK_SIZE:])
	return m + n, err
}

func (w Encoder) writeBlock(pt []byte) (int, error) {
	ct := w.crypt.Encrypt(pt)

	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, uint16(len(ct)))

	n, err := w.writer.Write(header)
	if err != nil {
		return n, err
	}

	m, err := w.writer.Write(ct)
	return n + m, err
}
