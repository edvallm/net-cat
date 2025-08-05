package server

import (
	"fmt"
	"net"
	"time"
)

// ------------------ Terminal Logging Utilities ------------------

func printInfo(msg string) {
	timestamp := "[" + time.Now().Format("2006/01/02 15:04:05") + "]"
	fmt.Println(timestamp + " " + msg)
}

// printUsage prints usage instructions.
func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}

// ------------------ Client Utility Helpers ------------------

func (s *Server) registerClient(name string, conn net.Conn) *Client {
	s.mu.Lock()
	// Assign color deterministically
	clientColor := userColors[len(s.groups[defaultGroup].clients)%len(userColors)]

	client := &Client{
		conn:  conn,
		name:  name,
		color: clientColor,
		group: defaultGroup,
	}

	s.groups[defaultGroup].clients[conn] = client
	s.mu.Unlock()

	return client
}

// userColors is the ANSI palette for client username coloring.
var userColors = []string{
	colorRed,
	colorGreen,
	colorYellow,
	colorBlue,
	colorMagenta,
	colorCyan,
	colorBrightRed,
	colorBrightGreen,
	colorBrightGreen,
	colorBrightBlue,
}

// removeClient safely removes a client from all maps and logs the reason.
func (s *Server) removeClient(client *Client, reason error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	groupName := client.group
	group, exists := s.groups[groupName]
	if exists {
		delete(group.clients, client.conn)
	}

	printInfo(fmt.Sprintf("removed client %s from group %s due to: %v", client.name, groupName, reason))
}

func (s *Server) totalClients() int {
	count := 0
	for _, group := range s.groups {
		count += len(group.clients)
	}
	return count
}

// ------------------ Argument / Input Validation ------------------

// IsPortValid checks if the port is a valid number between 1-65535.
func IsPortValid(port string) bool {
	var num uint16
	n, err := fmt.Sscanf(port, "%d", &num)
	if err != nil || n != 1 {
		return false
	}
	return num > 0
}

// ------------------ Broadcast Message Constructors ------------------

func NewSystemMessage(group, content string) BroadcastMessage {
	return BroadcastMessage{group: group, content: content, messageType: "system"}
}

func NewUserMessage(group, content, senderColor string) BroadcastMessage {
	return BroadcastMessage{group: group, content: content, messageType: "user", SenderColor: senderColor}
}

func NewNameChangeMessage(group, content string) BroadcastMessage {
	return BroadcastMessage{group: group, content: content, messageType: "namechange"}
}
