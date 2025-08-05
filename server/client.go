package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(conn)

	client, err := s.SetUpNewClient(reader, conn)
	if err != nil {
		s.Quit(client, "error setting up client")
		return
	}

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			s.Quit(client, "client disconnected")
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		s.ParseMessageOrCommand(client, msg)
		if msg == "/quit" {
			return
		}
	}
}

func (s *Server) IsNameTaken(name string) bool {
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
func (s *Server) SendHistory(client *Client, groupName string) {
	s.mu.Lock()
	group, ok := s.groups[groupName]
	if !ok {
		s.mu.Unlock()
		return
	}
	// Create a new slice with the same length as the history
	historyCopy := make([]BroadcastMessage, len(group.history))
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

func (s *Server) ParseMessageOrCommand(client *Client, msg string) {
	msg = strings.TrimSpace(msg)

	switch {
	case strings.HasPrefix(msg, "/name "):
		newNickname := strings.TrimPrefix(msg, "/name ")
		s.ChangeName(client, newNickname)

	case strings.HasPrefix(msg, "/join "):
		groupToJoin := strings.TrimPrefix(msg, "/join ")
		s.JoinGroup(client, groupToJoin)

	case msg == "/groups":
		s.GroupList(client)

	case msg == "/whereami":
		s.WhereAmI(client)

	case msg == "/who":
		s.Who(client)

	case msg == "/help":
		s.Help(client)

	case msg == "/clear":
		s.Clear(client)

	case msg == "/quit":
		s.Quit(client, "client issued /quit command")

	default:
		s.Message(client, msg)
	}
}

func (s *Server) SetName(reader *bufio.Reader, conn net.Conn) (string, error) {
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
		if s.IsNameTaken(name) {
			conn.Write([]byte("This name is already taken. Please choose another one: "))
			continue
		}
		break
	}
	return name, nil
}

func (s *Server) InstatiateGroup(group string) {
	s.mu.Lock()
	if s.groups[group] == nil {
		s.groups[group] = &Group{
			name:    group,
			clients: make(map[net.Conn]*Client),
			history: []BroadcastMessage{},
		}
	}
	s.mu.Unlock()
}

func (s *Server) SetUpNewClient(reader *bufio.Reader, conn net.Conn) (*Client, error) {
	name, err := s.SetName(reader, conn)
	if err != nil {
		fmt.Printf("Error: %v", err.Error())
		return nil, err
	}
	s.InstatiateGroup(defaultGroup)
	client := s.registerClient(name, conn)
	// Welcome messages
	client.conn.Write([]byte("\nYou are now in group: " + defaultGroup + "\n"))

	s.SendHistory(client, defaultGroup)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.name, defaultGroup))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	joinMsg := NewSystemMessage(defaultGroup, fmt.Sprintf("[%s] [%s] has joined the chat.\n", timestamp, client.name))
	s.BroadcastToGroup(joinMsg)

	s.mu.Lock()
	s.groups[client.group].history = append(s.groups[client.group].history, joinMsg)
	s.mu.Unlock()

	appendToLog(client.group, joinMsg.content)

	client.conn.Write([]byte(ansiBold + "Type /help to see all available commands.\n" + colorReset))
	return client, nil
}
