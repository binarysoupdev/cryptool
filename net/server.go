package net

import (
	"net"

	"github.com/binarysoupdev/go-extensions/errors"
)

type Handler func(clientID int, c *Conn)

type Server struct {
	net.Listener
}

func StartServer(port string) (Server, error) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return Server{}, errors.ChainFormat(err, "error starting host on port \"%s\"", port)
	}

	return Server{
		Listener: ln,
	}, nil
}

func (s Server) Listen(handle Handler, maxClients int) {
	clients := make(chan struct{}, maxClients)
	clientID := 0

	for {
		c, err := s.waitForClient()
		if err != nil {
			continue
		}

		if cap(clients) > 0 {
			clients <- struct{}{}
		}
		clientID++

		go s.handleClient(handle, c, clientID, clients)
	}
}

func (s Server) waitForClient() (*Conn, error) {
	c, err := s.Listener.Accept()
	if err != nil {
		return nil, err
	}

	return &Conn{
		Conn: c,
	}, nil
}

func (s Server) handleClient(handle Handler, c *Conn, clientID int, clients chan struct{}) {
	defer func() {
		c.Close()
		if cap(clients) > 0 {
			<-clients
		}
	}()

	handle(clientID, c)
}
