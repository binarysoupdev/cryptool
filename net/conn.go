package net

import (
	"net"

	"github.com/binarysoupdev/cryptool/crypt"
)

type Conn struct {
	net.Conn
	crypt     crypt.Crypt
	msgBuffer []byte
}
