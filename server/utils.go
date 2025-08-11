package server

import (
	"errors"
	"fmt"
	"net"
	"time"
)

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
	clientColor := s.nextANSIColor()
	s.mu.Lock()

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
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, group := range s.groups {
		count += len(group.clients)
	}
	return count
}

func (s *server) sendAndSave(msg message) {
	s.broadcastMessage(msg)
	s.appendHistory(msg)
	appendToLog(msg)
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

// Validate input against non printable ASCII characters and enforces maxMessageLength
func validateInput(s string) error {
	rs := []rune(s)
	if len(rs) > maxMessageLength {
		err := fmt.Sprintf("Message can't exceed %d characters.", maxMessageLength)
		return errors.New(err)
	}
	for _, r := range rs {
		if r < rune(32) || r == rune(127) {
			return errors.New("Non allowed characters detected. Message rejected.")
		}
	}
	return nil
}
