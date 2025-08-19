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
	conf, err := parseArgs(args)
	if err != nil {
		fmt.Println(err)
		printUsage()
		os.Exit(1)
	}

	// Initialize server
	s, err := initializeServer(conf)
	if err != nil {
		printInfo(fmt.Sprintf("unable to create server: %v", err))
		os.Exit(1)
	}

	// Print listening first (timestamped)
	printInfo(fmt.Sprintf("Listening on port: %s", s.conf.port))

	// Prepare and print Max clients message
	printInfo(fmt.Sprintf("Max clients: %d", conf.maxClients))

	if conf.color {
		printInfo("Color mode: ENABLED")
	} else {
		printInfo("Color mode: DISABLED")
	}

	// ListenAndAccept server accept loop
	if err := s.listenAndAccept(); err != nil {
		printInfo(fmt.Sprintf("Server error: %v", err))
		os.Exit(1)
	}
}

// ParseArgs handles --color/-c, --maxclients/-m, and optional port.
func parseArgs(args []string) (serverConfiguration, error) {
	conf := serverConfiguration{
		port:       DefaultPort,
		maxClients: defaultMaxClients,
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
			if !isValidNonNegativeNumber(args[i+1]) {
				return conf, fmt.Errorf("error: Invalid value for maxclients")
			}
			var mc int
			if _, err := fmt.Sscanf(args[i+1], "%d", &mc); err != nil || mc < 0 {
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
func initializeServer(config serverConfiguration) (*server, error) {
	if config.port == "" {
		config.port = DefaultPort
	}
	if config.maxClients < 0 {
		return nil, fmt.Errorf("error: Invalid max clients: %d", config.maxClients)
	}
	if !isPortValid(config.port) {
		return nil, fmt.Errorf("error: Invalid port number: %s", config.port)
	}

	return &server{
		groups:   make(map[string]*group),
		mu:       sync.Mutex{},
		conf:     config,
		quitch:   make(chan struct{}),
		colorSeq: 0,
	}, nil
}

// ListenAndAccept starts listening and accepts connections.
func (s *server) listenAndAccept() error {

	listener, err := net.Listen("tcp", ":"+s.conf.port)
	if err != nil {
		return fmt.Errorf("error listening on port %s: %w", s.conf.port, err)
	}
	s.listener = &listener
	defer listener.Close()

	go s.watchShutdown(listener)

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-s.quitch:
				return nil
			default:
				printInfo(fmt.Sprintf("Accept error: %v", err))
				continue
			}
		}
		client := &client{
			conn: conn,
		}

		if s.totalClients() >= s.conf.maxClients && s.conf.maxClients != 0 {
			s.sendln(client, "Server is full. Try again later.")
			client.conn.Close()
			continue
		}

		go s.handleClient(client)
	}
}

// Stops the listener, effectively shutting down the server
func (s *server) StopServer() error {
	select {
	case <-s.quitch:
		// skipping if already closed
	default:
		close(s.quitch)
	}
	if s.listener != nil {
		return (*s.listener).Close()
	}
	return nil
}

func (s *server) watchShutdown(listener net.Listener) {
	<-s.quitch
	listener.Close()
}
