package server

import (
	"fmt"
	"net"
	"os"
	"strings"
)

const (
	defaultPort       = "8989"
	defaultMaxClients = 10
)

func StartServer() {
	port, useColor := ParseArgs()

	if port == "" {
		return
	}

	s := NewServer(port, defaultMaxClients, useColor)

	s.Run()
}

func ParseArgs() (string, bool) {
	port := defaultPort
	useColor := false

	// Parse os.Args manually
	for _, arg := range os.Args[1:] {
		if arg == "--color" || arg == "-c" {
			useColor = true
		} else if !strings.HasPrefix(arg, "-") {
			port = arg
		} else {
			printError("[USAGE]: ./TCPChat [$port] [--color | -c]")
			return "", false
		}
	}

	// Validate port
	var p int
	_, err := fmt.Sscanf(port, "%d", &p)
	if err != nil || p < 1024 || p > 65535 {
		printWarning("Invalid port, using default port 8989")
		port = defaultPort
	} else {
		printInfo("Using port: " + port)
	}

	if useColor {
		printSuccess("Color mode: ENABLED")
	}
	return port, useColor
}

// Initialize server
func NewServer(port string, defaultMaxClients int, useColor bool) *Server {
	chatServer := &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
		Port:         port,
		MaxClients:   defaultMaxClients,
		Color:        useColor,
	}
	return chatServer
}

func (s *Server) Run() error {
	// Start listening
	listener, err := net.Listen("tcp", ":"+s.Port)
	if err != nil {
		return fmt.Errorf("Error starting server: %w", err)
	}
	defer listener.Close()

	printInfo("Listening on port: " + s.Port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			printWarning("Connection error: " + err.Error())
			continue
		}

		s.Mu.Lock()
		if s.ClientCount >= s.MaxClients {
			s.Mu.Unlock()
			conn.Write([]byte("Server full. Try again later.\n"))
			conn.Close()
			continue
		}
		s.Mu.Unlock()

		go s.handleClient(conn)
	}
}
