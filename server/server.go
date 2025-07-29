package server

import (
	"fmt"
	"net"
	"os"
	"strings"
)

const defaultPort = "8989"

func StartServer() {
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
			return
		}
	}

	// Validate port
	var p int
	_, err := fmt.Sscanf(port, "%d", &p)
	if err != nil || p < 1024 || p > 65535 {
		printWarning("invalid port, using default port 8989")
		port = defaultPort
	} else {
		printInfo("🔌 using port: " + port)
	}

	if useColor {
		printSuccess("✅ color mode: ENABLED")
	}

	// Initialize server
	chatServer := &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
		UserColors:   make(map[string]string),
		Color:        useColor, // <== pass color setting to Server struct
	}

	// Start listening
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		printError("error starting server: " + err.Error())
		return
	}
	defer listener.Close()

	printInfo("📡 Listening on port: " + port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			printWarning("connection error: " + err.Error())
			continue
		}

		chatServer.Mu.Lock()
		if chatServer.ClientCount >= 10 {
			chatServer.Mu.Unlock()
			conn.Write([]byte("server full. try again later.\n"))
			conn.Close()
			continue
		}
		chatServer.Mu.Unlock()

		go chatServer.handleClient(conn)
	}
}
