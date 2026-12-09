package net

import (
	"bytes"
	"crypto/rand"
	"errors"
	"net"

	"github.com/binarysoupdev/cryptool/crypt"
)

const CHALLENGE_SIZE = 256

type Handler func(clientID int, c Conn)
type ErrorHandler func(err error)

type Host struct {
	net.Listener
	password string
}

func StartSecureHost(port string, password string) (Host, error) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return Host{}, err
	}

	return Host{
		Listener: ln,
		password: password,
	}, nil
}

func (h Host) Listen(maxClients int, handle Handler, errHandle ErrorHandler) {
	clients := make(chan struct{}, maxClients)
	clientID := 0

	for {
		c, err := h.waitForClient()
		if err != nil {
			errHandle(err)
			continue
		}

		if cap(clients) > 0 {
			clients <- struct{}{}
		}
		clientID++

		go h.handleClient(handle, c, clientID, clients)
	}
}

func (h Host) handleClient(handle Handler, c Conn, clientID int, clients chan struct{}) {
	defer func() {
		c.Close()
		if cap(clients) > 0 {
			<-clients
		}
	}()

	handle(clientID, c)
}

func (h Host) waitForClient() (Conn, error) {
	c, err := h.Listener.Accept()
	if err != nil {
		return Conn{}, err
	}

	return h.encryptConnection(c)
}

func (h Host) encryptConnection(c net.Conn) (Conn, error) {
	conn := Conn{
		Conn: c,
	}

	crypt, salt := crypt.NewFromPassword(h.password)

	if err := conn.WriteMessage(salt); err != nil {
		return conn, err
	}

	challenge := make([]byte, CHALLENGE_SIZE)
	rand.Read(challenge)

	if err := conn.WriteMessage(challenge); err != nil {
		return conn, err
	}

	if err := h.validateChallenge(conn, crypt, challenge); err != nil {
		conn.SendResultError(err)
		return conn, err
	}

	if err := conn.SendResultOK(); err != nil {
		return conn, err
	}

	conn.crypt = crypt
	return conn, nil
}

func (h Host) validateChallenge(conn Conn, crypt crypt.Crypt, challenge []byte) error {
	ciphertext, err := conn.ReadMessage()
	if err != nil {
		return err
	}

	plaintext, err := crypt.Decrypt(ciphertext)
	if err != nil {
		return err
	}

	if !bytes.Equal(plaintext, challenge) {
		return errors.New("challenge does not match")
	}

	return nil
}
