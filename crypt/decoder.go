package crypt

import (
	"encoding/binary"
	"io"
)

type Decoder struct {
	crypt  Crypt
	reader io.Reader

	buffer []byte
	ptr    []byte
}

// Create a decoder that reads from r.
func (c Crypt) NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		crypt:  c,
		reader: r,
		buffer: []byte{},
	}
}

// Reads the next encrypted block from the reader and copies decrypted contents to b.
// Returns the number of plaintext bytes written to b, not the number consumed from the reader.
//
// May also buffer extra decrypted bytes if b is too small.
func (r *Decoder) Read(b []byte) (int, error) {
	var err error

	if len(r.ptr) == 0 {
		if r.ptr, err = r.readBlock(); err != nil {
			return 0, err
		}
	}

	n := copy(b, r.ptr)

	if n < len(r.ptr) {
		r.ptr = r.ptr[n:]
	} else {
		r.ptr = r.ptr[:0]
	}
	return n, nil
}

func (r Decoder) readBlock() ([]byte, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(r.reader, header); err != nil {
		return nil, err
	}

	ciphertext := make([]byte, binary.BigEndian.Uint16(header))
	if _, err := io.ReadFull(r.reader, ciphertext); err != nil {
		return nil, err
	}

	return r.crypt.DecryptAppend(r.buffer[:0], ciphertext)
}
