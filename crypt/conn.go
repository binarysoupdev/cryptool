package crypt

import (
	"io"
)

type Conn struct {
	decoder *Decoder
	encoder *Encoder
}

// Create a new encrypted connection using the given crypt object.
func NewConn(conn io.ReadWriter, crypt Crypt) Conn {
	return Conn{
		decoder: crypt.NewDecoder(conn),
		encoder: crypt.NewEncoder(conn),
	}
}

// Read the next encrypted block from the conn and copy decrypted contents to b.
func (c Conn) Read(b []byte) (int, error) {
	return c.decoder.Read(b)
}

// Write the contents of b to the conn as encrypted message blocks.
func (c Conn) Write(b []byte) (int, error) {
	return c.encoder.Write(b)
}
