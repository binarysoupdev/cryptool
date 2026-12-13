package crypt

import (
	"encoding/binary"
	"io"
)

type Decoder struct {
	crypt  Crypt
	reader io.Reader
	buffer []byte
}

// Create a decoder that reads from r.
func (c Crypt) NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		crypt:  c,
		reader: r,
		buffer: []byte{},
	}
}

// Reads from the reader and copies decrypted contents to b.
// Returns the number of actual bytes read before decoding, which may exceed the length of b.
//
// May buffer extra decrypted bytes if b is too small.
// Further bytes read from the buffer are NOT included in the return count, as they are not consumed from the reader.
func (r *Decoder) Decode(b []byte) (int, error) {
	n, m, err := r.readBuffer(b)
	if err != nil {
		return n, err
	}

	if m >= len(b) {
		return n, nil
	}

	n2, err := r.Decode(b[m:])
	return n + n2, err
}

func (r *Decoder) readBuffer(b []byte) (int, int, error) {
	var n int // bytes read from the reader
	var m int // bytes copied to b
	var err error

	if len(r.buffer) == 0 {
		r.buffer, n, err = r.readBlock()
		if err != nil {
			return n, m, err
		}
	}

	m = copy(b, r.buffer)

	if m < len(r.buffer) {
		r.buffer = r.buffer[m:]
	} else {
		r.buffer = []byte{}
	}

	return n, m, nil
}

func (r Decoder) readBlock() ([]byte, int, error) {
	header := make([]byte, 2)

	n, err := io.ReadFull(r.reader, header)
	if err != nil {
		return nil, n, err
	}

	ct := make([]byte, binary.BigEndian.Uint16(header))

	m, err := io.ReadFull(r.reader, ct)
	if err != nil {
		return nil, n + m, err
	}

	pt, err := r.crypt.Decrypt(ct)
	if err != nil {
		return nil, n + m, err
	}
	return pt, n + m, nil
}
