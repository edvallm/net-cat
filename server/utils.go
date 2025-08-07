package server

import (
	"fmt"
	"net"
	"time"
)

// ------------------ Terminal Logging Utilities ------------------

func printInfo(msg string) {
	fmt.Printf("[%s] %s\n", getTimestamp(), msg)
}

func getTimestamp() string {
	return time.Now().Format("2006/01/02 15:04:05")
}

// printUsage prints usage instructions.
func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}

// ------------------ Client Utility Helpers ------------------

func (s *server) registerClient(name string, conn net.Conn) *client {
	s.mu.Lock()
	// Assign color deterministically
	clientColor := userColors[len(s.groups[defaultGroup].clients)%len(userColors)]

	client := &client{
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
func (s *server) removeClient(client *client, reason error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	groupName := client.group
	group, exists := s.groups[groupName]
	if exists {
		delete(group.clients, client.conn)
	}

	printInfo(fmt.Sprintf("removed client %s from group %s due to: %v", client.name, groupName, reason))
}

func (s *server) totalClients() int {
	count := 0
	for _, group := range s.groups {
		count += len(group.clients)
	}
	return count
}

// ------------------ Argument / Input Validation ------------------

// IsPortValid checks if the port is a valid number between 1-65535.
func isPortValid(port string) bool {
	var num uint16
	n, err := fmt.Sscanf(port, "%d", &num)
	if err != nil || n != 1 {
		return false
	}
	return num > 0
}

// ------------------ Broadcast Message Constructors ------------------

func newSystemMessage(group, content string) broadcastMessage {
	return broadcastMessage{group: group, content: content, messageType: "system"}
}

func newUserMessage(group, content, senderColor string) broadcastMessage {
	return broadcastMessage{group: group, content: content, messageType: "user", SenderColor: senderColor}
}

func newNameChangeMessage(group, content string) broadcastMessage {
	return broadcastMessage{group: group, content: content, messageType: "namechange"}
}
