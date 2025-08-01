package server

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

// ------------------ Terminal Logging Utilities ------------------

// printInfo prints a cyan info message with timestamp.
func printInfo(msg string) {
	timestamp := time.Now().Format("2006/01/02 15:04:05")
	fmt.Println(ColorCyan + timestamp + " " + msg + ColorReset)
}

// printSuccess prints a green message (no timestamp).
func printSuccess(msg string) {
	fmt.Println(ColorGreen + msg + ColorReset)
}

// printWarning prints a yellow warning message.
func printWarning(msg string) {
	fmt.Println(ColorYellow + msg + ColorReset)
}

// printError prints a red error message.
func printError(msg string) {
	fmt.Println(ColorRed + msg + ColorReset)
}

// printUsage prints usage instructions.
func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}

// printListening logs the listening port (color if enabled).
func (s *Server) printListening() {
	msg := fmt.Sprintf("Listening on port: %s", s.Port)
	if s.Color {
		printInfo(msg)
	} else {
		log.Println(msg)
	}
}

// ------------------ Client Utility Helpers ------------------

func (s *Server) registerClient(name string, conn net.Conn) *Client {
	groupName := defaultGroup

	// Ensure group exists
	if s.Groups[groupName] == nil {
		s.Groups[groupName] = &Group{
			Name:    groupName,
			Clients: make(map[net.Conn]*Client),
			History: []string{},
		}
	}

	// Assign color deterministically
	clientColor := userColors[len(s.Groups[groupName].Clients)%len(userColors)]

	client := &Client{
		Conn:  conn,
		Name:  name,
		Color: clientColor,
		Group: groupName,
	}

	s.Groups[groupName].Clients[conn] = client

	return client
}

// userColors is the ANSI palette for client username coloring.
var userColors = []string{ColorRed, ColorGreen, ColorYellow, ColorBlue, ColorMagenta, ColorCyan}

// extractNameFromMessage parses [timestamp][name]: format and extracts the name.
func extractNameFromMessage(msg string) string {
	start := strings.Index(msg, "]") + 1
	end := strings.Index(msg[start:], "]")
	if start < 0 || end < 0 {
		return ""
	}
	nameWithBracket := msg[start : start+end+1]
	return strings.Trim(nameWithBracket, "[]")
}

func (s *Server) findClientByName(name string) *Client {
	for _, group := range s.Groups {
		for _, client := range group.Clients {
			if client.Name == name {
				return client
			}
		}
	}
	return nil
}

// removeClient safely removes a client from all maps and logs the reason.
func (s *Server) removeClient(client *Client, reason error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	groupName := client.Group
	group, exists := s.Groups[groupName]
	if exists {
		delete(group.Clients, client.Conn)

		// Remove group if it has no clients left
		if len(group.Clients) == 0 {
			delete(s.Groups, groupName)
		}
	}

	printWarning(fmt.Sprintf("removed client %s from group %s due to: %v", client.Name, groupName, reason))
}

func (s *Server) totalClients() int {
	count := 0
	for _, group := range s.Groups {
		count += len(group.Clients)
	}
	return count
}

// ------------------ Argument / Input Validation ------------------

// IsPortValid checks if the port is a valid number between 1024–65535.
func IsPortValid(port string) bool {
	if len(port) == 0 || len(port) > 5 {
		return false
	}
	var p int
	for _, c := range port {
		if c < '0' || c > '9' {
			return false
		}
		p = p*10 + int(c-'0')
		if p > 65535 {
			return false
		}
	}
	return p >= 1024
}

// isPositiveInt returns the integer value of a string if it represents a positive number.
func isPositiveInt(s string) (int, bool) {
	if len(s) == 0 {
		return 0, false
	}
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, n > 0
}

// parseMaxClients returns a valid maxClients value or default if invalid.
func parseMaxClients(arg string, args []string, color bool) int {
	mc, ok := isPositiveInt(arg)
	if ok && mc > 0 {
		return mc
	}
	colorEnabled := color
	if !colorEnabled {
		for _, a := range args {
			if a == "-c" || a == "--color" {
				colorEnabled = true
				break
			}
		}
	}
	warning := fmt.Sprintf("Warning: Invalid value for maxclients: %s. Using default (%d).", arg, DefaultMaxClients)
	if colorEnabled {
		fmt.Println(ColorYellow + warning + ColorReset)
	} else {
		fmt.Println(warning)
	}
	return DefaultMaxClients
}

func safeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				printError(fmt.Sprintf("Recovered from panic: %v", r))
			}
		}()
		fn()
	}()
}

func safeWrite(conn net.Conn, msg string) {
	safeGo(func() {
		_, _ = conn.Write([]byte(msg))
	})
}

// ------------------ Broadcast Message Constructors ------------------

func NewSystemMessage(group, content string) BroadcastMessage {
	return BroadcastMessage{Group: group, Content: content, Type: "system"}
}

func NewUserMessage(group, content, senderColor string) BroadcastMessage {
	return BroadcastMessage{Group: group, Content: content, Type: "user", SenderColor: senderColor}
}

func NewNameChangeMessage(group, content string) BroadcastMessage {
	return BroadcastMessage{Group: group, Content: content, Type: "namechange"}
}
