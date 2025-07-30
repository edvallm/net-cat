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

const defaultPort = "8989"

// StartServer launches the chat server; args can include "--color" or a custom port.
func StartServer(args ...string) {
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
			printError("[USAGE]: ./TCPChat [server] [--color|-c] [<port>]")
			return
		}
	}

	if useColor {
		printSuccess("✅ color mode: ENABLED")
	}

	// Initialize server state
	chatServer := &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
		UserColors:   make(map[string]string),
		Color:        useColor, // pass color setting to Server struct
	}

	// Start listening on the chosen port
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		printError("error starting server: " + err.Error())
		return
	}
	defer listener.Close()

	printInfo("📡 Listening on port: " + port)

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
				printInfo("✅ Server shutdown complete")
				break
			}
			// Otherwise log a transient accept error
			printWarning("connection error: " + err.Error())
			continue
		}

		// Enforce maximum client limit
		chatServer.Mu.Lock()
		if chatServer.ClientCount >= 10 {
			chatServer.Mu.Unlock()
			conn.Write([]byte("server full. try again later.\n"))
			conn.Close()
			continue
		}
		chatServer.Mu.Unlock()

		// Launch client handler in a panic-safe wrapper
		go func(c net.Conn) {
			defer func() {
				if r := recover(); r != nil {
					printError(fmt.Sprintf("panic in client handler: %v", r)) // log panics
				}
			}()
			chatServer.handleClient(c)
		}(conn)
	}
}
