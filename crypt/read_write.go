package crypt

import (
	"io"
)

// ReadWriter is a wrapper for the ReadWriter interface.
// Implements Read and Write using the crypt encoders.
type ReadWriter struct {
	io.ReadWriter
	Crypt Crypt
}

// Create a new ReadWriter with the provided crypt object.
func NewReadWriter(rw io.ReadWriter, crypt Crypt) ReadWriter {
	return ReadWriter{
		ReadWriter: rw,
		Crypt:      crypt,
	}
}

// Read bytes from the reader and decrypt contents to b.
// Returns the number of actual bytes read, not the resulting plaintext size.
func (rw ReadWriter) Read(b []byte) (int, error) {
	return rw.Crypt.NewDecoder(rw.ReadWriter).Decode(b)
}

// Write the encrypted contents of b to the writer.
// Returns the number of actual bytes written, not the initial plaintext size.
func (rw ReadWriter) Write(b []byte) (int, error) {
	return rw.Crypt.NewEncoder(rw.ReadWriter).Encode(b)
}
