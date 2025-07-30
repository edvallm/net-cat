package server

import (
	"net"
	"sync"
)

type Client struct {
	Conn  net.Conn
	Name  string
	Color string
}

type Server struct {
	Groups       map[string]map[net.Conn]*Client // groupName → (conn → Client)
	ClientGroups map[net.Conn]string             // conn → groupName
	GroupHistory map[string][]string             // groupName → messages
	UserColors   map[string]string               // map[name]ANSI_color
	ClientCount  int
	Mu           sync.Mutex
	Port         string
	MaxClients   int
	Color        bool
}
