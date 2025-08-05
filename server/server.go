// server/server.go
package server

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

// StartServer parses args, initializes and runs the server.
func StartServer(args []string) {
	// Parse CLI arguments
	conf, err := ParseArgs(args)
	if err != nil {
		fmt.Println(err)
		printUsage()
		os.Exit(1)
	}

	// Initialize server
	s, err := InitializeServer(conf)
	if err != nil {
		printInfo(fmt.Sprintf("unable to create server: %v", err))
		os.Exit(1)
	}

	// Print listening first (timestamped)
	printInfo(fmt.Sprintf("Listening on port: %s", s.Port))

	// Prepare and print Max clients message
	printInfo(fmt.Sprintf("Max clients: %d", conf.maxClients))

	if conf.color {
		printInfo("Color mode: ENABLED")
	} else {
		printInfo("Color mode: DISABLED")
	}

	// ListenAndAccept server accept loop
	if err := s.ListenAndAccept(); err != nil {
		printInfo(fmt.Sprintf("Server error: %v", err))
		os.Exit(1)
	}
}

// ParseArgs handles --color/-c, --maxclients/-m, and optional port.
func ParseArgs(args []string) (ServerConfiguration, error) {
	conf := ServerConfiguration{
		port:       DefaultPort,
		maxClients: DefaultMaxClients,
		color:      false,
	}
	portSet := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--color", "-c":
			conf.color = true
		case "--maxclients", "-m":
			if i+1 >= len(args) {
				return conf, fmt.Errorf("error: Missing value for maxclients")
			}
			var mc int
			if _, err := fmt.Sscanf(args[i+1], "%d", &mc); err != nil || mc <= 0 {
				return conf, fmt.Errorf("error: Invalid value for maxclients")
			}
			conf.maxClients = mc
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				return conf, fmt.Errorf("error: Unknown flag: %v", args[i])
			}
			// first non-flag is port
			if !portSet {
				conf.port = args[i]
				portSet = true
			} else {
				return conf, fmt.Errorf("unexpected argument: %s", args[i])
			}
		}
	}
	return conf, nil
}

// InitializeServer creates a Server with default settings and maps, and logs startup.
func InitializeServer(config ServerConfiguration) (*Server, error) {
	if config.port == "" {
		config.port = DefaultPort
	}
	if config.maxClients <= 0 {
		config.maxClients = DefaultMaxClients
	}
	if !IsPortValid(config.port) {
		return nil, fmt.Errorf("error: Invalid port number: %s", config.port)
	}

	return &Server{
		Groups:     make(map[string]*Group),
		Mu:         sync.Mutex{},
		Port:       config.port,
		MaxClients: config.maxClients,
		Color:      config.color,
		Quitch:     make(chan struct{}),
	}, nil
}

// ListenAndAccept starts listening and accepts connections.
func (s *Server) ListenAndAccept() error {

	listener, err := net.Listen("tcp", ":"+s.Port)
	if err != nil {
		return fmt.Errorf("error listening on port %s: %w", s.Port, err)
	}
	s.Listener = &listener
	defer listener.Close()

	go s.watchShutdown(listener)

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-s.Quitch:
				return nil
			default:
				printInfo(fmt.Sprintf("Accept error: %v", err))
				continue
			}
		}

		s.Mu.Lock()
		if s.totalClients() >= s.MaxClients {
			s.Mu.Unlock()
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			continue
		}
		s.Mu.Unlock()

		go s.handleClient(conn)
	}
}

// Stops the listener, effectively shutting down the server
func (s *Server) StopServer() error {
	select {
	case <-s.Quitch:
		// skipping if already closed
	default:
		close(s.Quitch)
	}
	if s.Listener != nil {
		return (*s.Listener).Close()
	}
	return nil
}

func (s *Server) watchShutdown(listener net.Listener) {
	<-s.Quitch
	listener.Close()
}
