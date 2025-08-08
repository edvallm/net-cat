package server

import (
	"net"
	"sync"
)

type client struct {
	conn  net.Conn
	name  string
	color string
	group string
}

type group struct {
	name    string
	clients map[net.Conn]*client
	history []message
}

type server struct {
	groups   map[string]*group
	mu       sync.Mutex
	conf     serverConfiguration
	listener *net.Listener
	quitch   chan struct{}
	colorSeq int
}

type serverConfiguration struct {
	port       string
	maxClients int
	color      bool
}
