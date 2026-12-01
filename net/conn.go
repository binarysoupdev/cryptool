package net

import (
	"net"

	"github.com/binarysoupdev/cryptool/crypt"
	"github.com/binarysoupdev/go-extensions/errors"
)

type Conn struct {
	net.Conn
	crypt     crypt.Crypt
	msgBuffer []byte
}

func Connect(addr string) (*Conn, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, errors.ChainFormat(err, "error dialing host at \"%s\"", addr)
	}

	return &Conn{
		Conn: c,
	}, nil
}

func (c Conn) IsEncrypted() bool {
	return !c.crypt.IsNil()
}

func (c *Conn) SetEncryption(crypt crypt.Crypt) {
	c.crypt = crypt
}

func (c *Conn) ClearEncryption() {
	c.crypt = crypt.Crypt{}
}
