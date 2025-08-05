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
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for _, group := range s.Groups {
		for _, existingClient := range group.Clients {
			if existingClient.Name == name {
				return true
			}
		}
	}
	return false
}

// Send chat history for the group, preserving each user's color on the prefix
func (s *Server) SendHistory(client *Client, groupName string) {
	s.Mu.Lock()
	group, ok := s.Groups[groupName]
	if !ok {
		s.Mu.Unlock()
		return
	}
	// Create a new slice with the same length as the history
	historyCopy := make([]BroadcastMessage, len(group.History))
	copy(historyCopy, group.History) // copy the elements
	s.Mu.Unlock()

	for _, msg := range historyCopy {
		// Pre-format the broadcast message
		var output string
		if s.conf.color {
			output = colorizeMessage(msg)
		} else {
			output = msg.Content
		}
		client.Conn.Write([]byte(output))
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
	s.Mu.Lock()
	if s.Groups[group] == nil {
		s.Groups[group] = &Group{
			Name:    group,
			Clients: make(map[net.Conn]*Client),
			History: []BroadcastMessage{},
		}
	}
	s.Mu.Unlock()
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
	client.Conn.Write([]byte("\nYou are now in group: " + defaultGroup + "\n"))

	s.SendHistory(client, defaultGroup)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.Name, defaultGroup))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	joinMsg := NewSystemMessage(defaultGroup, fmt.Sprintf("[%s] [%s] has joined the chat.\n", timestamp, client.Name))
	s.BroadcastToGroup(joinMsg)

	s.Mu.Lock()
	s.Groups[client.Group].History = append(s.Groups[client.Group].History, joinMsg)
	s.Mu.Unlock()

	appendToLog(client.Group, joinMsg.Content)

	client.Conn.Write([]byte(AnsiBold + "Type /help to see all available commands.\n" + AnsiReset))
	return client, nil
}
