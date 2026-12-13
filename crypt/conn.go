package crypt

import (
	"net"
)

// Conn is a wrapper for the net.Conn interface.
// Adds support for reading and writing encrypted streams.
type Conn struct {
	net.Conn
	Crypt Crypt
}

// Create a new Conn with the provided crypt object.
func NewConn(c net.Conn, crypt Crypt) *Conn {
	return &Conn{
		Conn:  c,
		Crypt: crypt,
	}
}

// Read bytes from the connection and decrypt contents to b.
// Returns the number of actual bytes read, not the resulting plaintext size.
func (c Conn) Read(b []byte) (int, error) {
	return c.Crypt.NewDecoder(c.Conn).Decode(b)
}

// Write the encrypted contents of b to the connection.
// Returns the number of actual bytes written, not the initial plaintext size.
func (c Conn) Write(b []byte) (int, error) {
	return c.Crypt.NewEncoder(c.Conn).Encode(b)
}
