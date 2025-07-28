package server

import (
	"net"
	"sync"
)

type Client struct {
	Conn net.Conn
	Name string
}

var (
	groups       = make(map[string]map[net.Conn]*Client)
	clientGroups = make(map[net.Conn]string)
	groupHistory = make(map[string][]string)
	clientCount  int
	mu           sync.Mutex
)
