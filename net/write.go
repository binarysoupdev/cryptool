package net

import (
	"encoding/binary"
)

func (c Conn) WriteMessage(msg []byte) error {
	_, err := c.Write(msg)
	return err
}

func (c Conn) Write(b []byte) (int, error) {
	if !c.crypt.IsNil() {
		b = c.crypt.Encrypt(b)
	}

	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, uint16(len(b)))

	_, err := c.Conn.Write(header)
	if err != nil {
		return 0, err
	}

	n, err := c.Conn.Write(b)
	if err != nil {
		return 0, err
	}

	return n, nil
}
