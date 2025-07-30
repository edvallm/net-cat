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

	// Parse os.Args manually, skipping the mode token
	for _, arg := range os.Args[1:] {

		// Skip the "server" or "client" mode token entirely
		if arg == "server" || arg == "client" {
			continue
		}

		// Enable color mode if requested
		if arg == "--color" || arg == "-c" {
			useColor = true

			// Treat non-flag argument as port number
		} else if !strings.HasPrefix(arg, "-") {
			var p int
			if _, err := fmt.Sscanf(arg, "%d", &p); err != nil || p < 1024 || p > 65535 {
				printWarning("invalid port \"" + arg + "\", using default port " + defaultPort)
			} else {
				port = arg
			}

			// Any other flag is unrecognized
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
		printInfo("⚠️ Shutting down server...") // log shutdown
		listener.Close()                        // break out of Accept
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
