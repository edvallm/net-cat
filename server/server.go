package server

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const (
	defaultPort       = "8989"
	defaultMaxClients = 10
)

func StartServer(args ...string) {
	port, maxClients, useColor := ParseArgs(args...)

	s := NewServer(port, maxClients, useColor)

	s.Run()
}

func ParseArgs(args ...string) (string, int, bool) {
	port := defaultPort
	maxClients := defaultMaxClients
	useColor := false
	portSet := false

	i := 0
	for i < len(args) {
		arg := args[i]

		switch arg {
		case "--color", "-c":
			useColor = true
			i++

		case "--maxclients", "-m":
			if i+1 >= len(args) {
				printError("Missing value for maxclients")
				printUsage()
			}
			var mc int
			if _, err := fmt.Sscanf(args[i+1], "%d", &mc); err != nil || mc <= 0 {
				printError("Invalid value for maxclients")
				printUsage()
			}
			maxClients = mc
			i += 2

		default:
			if strings.HasPrefix(arg, "-") {
				printError("Unknown flag: " + arg)
				printUsage()
			}
			if !portSet {
				var p int
				if _, err := fmt.Sscanf(arg, "%d", &p); err != nil || p < 1024 || p > 65535 {
					printError("Invalid port number")
					printUsage()
				}
				port = arg
				portSet = true
				i++
			} else {
				printError("Unexpected argument: " + arg)
				printUsage()
			}
		}
	}

	printInfo("Using port: " + port)
	printInfo(fmt.Sprintf("Max clients: %d", maxClients))
	if useColor {
		printSuccess("Color mode: ENABLED")
	}

	return port, maxClients, useColor
}

func printUsage() {
	printError("[USAGE]: ./TCPChat [$port] [--maxclients | -m] <value> [--color | -c]")
	os.Exit(1)
}

// Initialize server
func NewServer(port string, maxClients int, useColor bool) *Server {
	chatServer := &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
		Port:         port,
		MaxClients:   maxClients,
		UserColors:   make(map[string]string),
		Color:        useColor,
	}
	return chatServer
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
