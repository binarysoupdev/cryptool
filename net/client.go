package net

import (
	"net"

	"github.com/binarysoupdev/cryptool/crypt"
)

func ConnectSecureHost(addr string, password func() string) (Conn, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return Conn{}, err
	}

	return encryptClientConnection(c, password)
}

func encryptClientConnection(c net.Conn, password func() string) (Conn, error) {
	conn := Conn{
		Conn: c,
	}

	salt, err := conn.ReadMessage()
	if err != nil {
		return conn, err
	}

	challenge, err := conn.ReadMessage()
	if err != nil {
		return conn, err
	}

	crypt := crypt.LoadFromPassword(password(), salt)
	if err := conn.WriteMessage(crypt.Encrypt(challenge)); err != nil {
		return conn, err
	}

	if err := conn.CheckResult(); err != nil {
		return conn, err
	}

	conn.crypt = crypt
	return conn, nil
}
