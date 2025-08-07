package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func (s *server) handleClient(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(conn)

	client, err := s.setUpNewClient(reader, conn)
	if err != nil {
		s.quitCommand(client, "error setting up client")
		return
	}

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			s.quitCommand(client, "client disconnected")
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		s.parseMessageOrCommand(client, msg)
		if msg == "/quit" {
			return
		}
	}
}

func (s *server) isNameTaken(name string) bool {
	// Check if name already exists in any group
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, group := range s.groups {
		for _, existingClient := range group.clients {
			if existingClient.name == name {
				return true
			}
		}
	}
	return false
}

// Send chat history for the group, preserving each user's color on the prefix
func (s *server) sendHistory(client *client, groupName string) {
	s.mu.Lock()
	group, ok := s.groups[groupName]
	if !ok {
		s.mu.Unlock()
		return
	}
	// Create a new slice with the same length as the history
	historyCopy := make([]broadcastMessage, len(group.history))
	copy(historyCopy, group.history) // copy the elements
	s.mu.Unlock()

	for _, msg := range historyCopy {
		// Pre-format the broadcast message
		var output string
		if s.conf.color {
			output = colorizeMessage(msg)
		} else {
			output = msg.content
		}
		client.conn.Write([]byte(output))
	}
}

func (s *server) parseMessageOrCommand(client *client, msg string) {
	msg = strings.TrimSpace(msg)

	switch {
	case strings.HasPrefix(msg, "/name "):
		newNickname := strings.TrimPrefix(msg, "/name ")
		s.changeNameCommand(client, newNickname)

	case strings.HasPrefix(msg, "/join "):
		groupToJoin := strings.TrimPrefix(msg, "/join ")
		s.joinGroupCommand(client, groupToJoin)

	case msg == "/groups":
		s.groupListCommand(client)
	case msg == "/whereami":
		s.whereAmICommand(client)
	case msg == "/who":
		s.whoCommand(client)
	case msg == "/help":
		s.helpCommand(client)
	case msg == "/clear":
		s.clearScreenCommand(client)
	case msg == "/quit":
		s.quitCommand(client, "client issued /quit command")
	default:
		s.messageCommand(client, msg)
	}
}

func (s *server) setName(reader *bufio.Reader, conn net.Conn) (string, error) {
	var name string
	conn.Write([]byte(initialNamePrompt))
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			printInfo("error reading name: " + err.Error())
			return "", err
		}
		name = strings.TrimSpace(input)
		if name == "" {
			conn.Write([]byte("Empty names are not allowed. Please choose a name: "))
			continue
		}
		if s.isNameTaken(name) {
			conn.Write([]byte("This name is already taken. Please choose another one: "))
			continue
		}
		break
	}
	return name, nil
}

func (s *server) instatiateGroup(groupName string) {
	s.mu.Lock()
	if s.groups[groupName] == nil {
		s.groups[groupName] = &group{
			name:    groupName,
			clients: make(map[net.Conn]*client),
			history: []broadcastMessage{},
		}
	}
	s.mu.Unlock()
}

func (s *server) setUpNewClient(reader *bufio.Reader, conn net.Conn) (*client, error) {
	name, err := s.setName(reader, conn)
	if err != nil {
		fmt.Printf("Error: %v", err.Error())
		return nil, err
	}
	s.instatiateGroup(defaultGroup)
	client := s.registerClient(name, conn)
	// Welcome messages
	client.conn.Write([]byte("\nYou are now in group: " + defaultGroup + "\n"))

	s.sendHistory(client, defaultGroup)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.name, defaultGroup))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	joinMsg := newSystemMessage(defaultGroup, fmt.Sprintf("[%s] [%s] has joined the chat.\n", timestamp, client.name))
	s.broadcastToGroup(joinMsg)

	s.mu.Lock()
	s.groups[client.group].history = append(s.groups[client.group].history, joinMsg)
	s.mu.Unlock()

	appendToLog(client.group, joinMsg.content)

	client.conn.Write([]byte(ansiBold + "Type /help to see all available commands.\n" + ansiReset))
	return client, nil
}
