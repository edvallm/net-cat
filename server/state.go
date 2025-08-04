package server

import (
	"net"
	"sync"
)

type Client struct {
	Conn  net.Conn
	Name  string
	Color string
	Group string
}

type Group struct {
	Name    string
	Clients map[net.Conn]*Client
	History []BroadcastMessage
}

type Server struct {
	Groups     map[string]*Group
	Mu         sync.Mutex
	Port       string
	MaxClients int
	Color      bool
	Listener   *net.Listener
	Quitch     chan struct{}
}

type ServerConfiguration struct {
	port       string
	maxClients int
	color      bool
}

type BroadcastMessage struct {
	Group       string
	Content     string
	Type        string // system | user | namechange
	SenderColor string // used for "user" messages
}
