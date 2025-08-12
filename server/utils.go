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
	client := &client{
		conn:  conn,
		name:  name,
		color: clientColor,
		group: defaultGroup,
	}
	s.joinClientToGroup(client, defaultGroup)
	return client
}

func (s *server) removeClient(client *client, reason error) {
	s.removeClientFromGroup(client.conn, client.group)
	printInfo(fmt.Sprintf("removed client %s from group %s due to: %v", client.name, client.group, reason))
}

func (s *server) totalClients() int {
	groups := s.getGroups()
	count := 0
	for _, group := range groups {
		count += len(group.clients)
	}
	return count
}

func (s *server) sendAndSave(msg message) {
	s.broadcastMessage(msg)
	s.appendHistory(msg)
	appendToLog(msg)
}

func (g *group) isEmpty() bool {
	emptyGroup := group{}
	if g == &emptyGroup {
		return true
	}
	return false
}

func (s *server) getGroups() []group {
	s.mu.Lock()
	defer s.mu.Unlock()
	groups := make([]group, 0, len(s.groups))
	for _, group := range s.groups {
		groups = append(groups, *group)
	}
	return groups
}

func (s *server) getGroup(groupName string) group {
	s.mu.Lock()
	defer s.mu.Unlock()
	selectedGroup, exists := s.groups[groupName]
	if !exists {
		return group{}
	}
	return *selectedGroup
}

func (s *server) removeClientFromGroup(conn net.Conn, groupName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.groups[groupName].clients, conn)
}

func (s *server) joinClientToGroup(client *client, groupName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[groupName].clients[client.conn] = client
	client.group = groupName
}

func (c *client) getGroup() string {
	return c.group
}

func (s *server) getHistory(client *client) []message {
	group := s.getGroup(client.group)
	if group.isEmpty() {
		return nil
	}
	history := make([]message, len(group.history))
	copy(history, group.history) // copy the elements
	return history
}

func (s *server) formatOutputMsg(msg message) string {
	if s.conf.color {
		return msg.getColored()
	}
	return msg.getPlain()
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

func (s *server) validateName(name string) error {
	if name == "" {
		return errors.New("Empty names are not allowed.")
	}
	if len([]rune(name)) > maxNameLength {
		return errors.New("Names can have up to " + fmt.Sprintf("%d", maxNameLength) + " characters.")
	}
	if s.isNameTaken(name) {
		return errors.New("This name is already taken.")
	}
	return nil
}

func validateGroupName(name string) error {
	if len([]rune(name)) > maxGroupLength {
		return fmt.Errorf("Group name can be up to %d characters.\n", maxGroupLength)
	}
	if name == "" {
		return errors.New("Group name cannot be empty.\n")
	}
	return nil
}
