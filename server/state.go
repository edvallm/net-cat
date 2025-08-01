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
	History []string
}

type Server struct {
	Groups     map[string]*Group
	Mu         sync.Mutex
	Port       string
	MaxClients int
	Color      bool
}

type ServerConfiguration struct {
	port       string
	maxClients int
	color      bool
}
