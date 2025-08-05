package server

import (
	"net"
	"sync"
)

type Client struct {
	conn  net.Conn
	name  string
	color string
	group string
}

type Group struct {
	name    string
	clients map[net.Conn]*Client
	history []BroadcastMessage
}

type Server struct {
	groups   map[string]*Group
	mu       sync.Mutex
	conf     ServerConfiguration
	listener *net.Listener
	quitch   chan struct{}
}

type ServerConfiguration struct {
	port       string
	maxClients int
	color      bool
}

type BroadcastMessage struct {
	group       string
	content     string
	messageType string // system | user | namechange
	SenderColor string // used for "user" messages
}
