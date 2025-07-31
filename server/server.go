package server

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	defaultPort       = "8989"
	defaultMaxClients = 10
)

type ServerConfiguration struct {
	port       string
	maxClients int
	color      bool
}

func StartServer(args []string) {
	parsedConfiguration, err := ParseArgs(args)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		printUsage()
	}
	s, e := NewServer(parsedConfiguration)
	if e != nil {
		fmt.Printf("%v\n", err.Error())
	}
	s.Run()
}

func ParseArgs(args []string) (ServerConfiguration, error) {
	conf := ServerConfiguration{
		port:       defaultPort,
		maxClients: defaultMaxClients,
		color:      false,
	}
	portSet := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--color", "-c":
			conf.color = true
		case "--maxclients", "-m":
			if i+1 >= len(args) {
				return ServerConfiguration{}, fmt.Errorf("error: Missing value for maxclients")
			}
			mc, err := strconv.Atoi(args[i+1])
			if err != nil || mc <= 0 {
				return ServerConfiguration{}, fmt.Errorf("error: Invalid value for maxclients")
			}
			conf.maxClients = mc
			i++
		default:
			if strings.HasPrefix(arg, "-") {
				return ServerConfiguration{}, fmt.Errorf("error: Unknown flag: %v", arg)
			}
			if !portSet && i != 1 {
				if IsPortValid(arg) {
					conf.port = arg
				} else {
					return ServerConfiguration{}, fmt.Errorf("error: Invalid port number")
				}
				portSet = true
			} else {
				return ServerConfiguration{}, fmt.Errorf("error: Unexpected argument: %v", arg)
			}
		}
	}
	return conf, nil
}

func IsPortValid(port string) bool {
	p, err := strconv.Atoi(port)
	if err != nil || p < 1024 || p > 65535 {
		return false
	}
	return true
}

// Initialize server
func NewServer(config ServerConfiguration) (*Server, error) {
	if config.port == "" {
		config.port = defaultPort
	}
	if config.maxClients <= 0 {
		config.maxClients = defaultMaxClients
	}
	if !IsPortValid(config.port) {
		return nil, fmt.Errorf("error: Invalid port number")
	}
	return &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
		Port:         config.port,
		MaxClients:   config.maxClients,
		UserColors:   make(map[string]string),
		Color:        config.color,
	}, nil
}

// Run starts the TCP server and blocks; returns error on listen failure
func (s *Server) Run() error {
	// Start listening
	listener, err := net.Listen("tcp", ":"+s.Port)
	if err != nil {
		return fmt.Errorf("error starting server: %w", err)
	}
	defer listener.Close()

	// Accept loop
	for {
		conn, err := listener.Accept()
		if err != nil {
			printWarning("Connection error: " + err.Error())
			continue
		}

		s.Mu.Lock()
		if s.ClientCount >= s.MaxClients {
			s.Mu.Unlock()
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			continue
		}
		s.ClientCount++
		s.Mu.Unlock()

		go func(c net.Conn) {
			defer func() {
				if r := recover(); r != nil {
					printError(fmt.Sprintf("panic in client handler: %v", r))
				}
				// decrement client count
				s.Mu.Lock()
				s.ClientCount--
				s.Mu.Unlock()
			}()
			s.handleClient(c)
		}(conn)
	}

}
