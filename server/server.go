package server

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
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
				return ServerConfiguration{}, fmt.Errorf("Error: Missing value for maxclients")
			}
			mc, err := strconv.Atoi(args[i+1])
			if err != nil || mc <= 0 {
				return ServerConfiguration{}, fmt.Errorf("Error: Invalid value for maxclients")
			}
			conf.maxClients = mc
			i++
		default:
			if strings.HasPrefix(arg, "-") {
				return ServerConfiguration{}, fmt.Errorf("Error: Unknown flag: %v", arg)
			}
			if !portSet && i != 1 {
				if IsPortValid(arg) {
					conf.port = arg
				} else {
					return ServerConfiguration{}, fmt.Errorf("Error: Invalid port number")
				}
				portSet = true
			} else {
				return ServerConfiguration{}, fmt.Errorf("Error: Unexpected argument: %v\n", arg)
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

func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m] <value> [--color | -c]")
	os.Exit(1)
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
		return nil, fmt.Errorf("Error: Invalid port number")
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

func (s *Server) Run() error {
	// Start listening
	listener, err := net.Listen("tcp", ":"+s.Port)
	if err != nil {
		return fmt.Errorf("error starting server: %w", err)
	}
	defer listener.Close()

	printInfo("Listening on port: " + s.Port)

	// Setup graceful shutdown on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		printInfo("Shutting down server...") // log shutdown
		listener.Close()                     // break out of Accept
	}()

	// Accept loop: handle incoming connections
	for {
		conn, err := listener.Accept()
		if err != nil {
			// If we're shutting down, exit the loop quietly
			if ctx.Err() != nil {
				printInfo("Server shutdown complete")
				break
			}
			// Otherwise log a transient accept error
			printWarning("Connection error: " + err.Error())
			continue
		}

		// Enforce maximum client limit
		s.Mu.Lock()
		if s.ClientCount >= s.MaxClients {
			s.Mu.Unlock()
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			continue
		}
		s.Mu.Unlock()

		// Launch client handler in a panic-safe wrapper
		go func(c net.Conn) {
			defer func() {
				if r := recover(); r != nil {
					printError(fmt.Sprintf("panic in client handler: %v", r)) // log panics
				}
			}()
			s.handleClient(c)
		}(conn)
	}

	return nil
}
