package server

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
)

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(conn)

	client, err := s.SetUpNewComerClient(reader, conn)
	if err != nil {
		s.HandleDisconnect(client)
		return
	}

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			s.HandleDisconnect(client)
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		s.ParseMessageOrCommand(client, msg)
	}
}

func (s *Server) HandleDisconnect(client *Client) {
	printWarning(fmt.Sprintf("%s has left the chat", client.Name))

	var groupName string

	s.Mu.Lock()
	for name, group := range s.Groups {
		if _, ok := group.Clients[client.Conn]; ok {
			groupName = name
			break
		}
	}
	s.Mu.Unlock()

	s.removeClient(client, errors.New("client disconnected"))

	leaveMsg := fmt.Sprintf("%s has left our chat\n", client.Name)
	s.BroadcastToGroup(NewSystemMessage(groupName, leaveMsg))

	appendToLog(groupName, leaveMsg)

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
		if s.Color {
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
		s.Quit(client)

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
			printError("error reading name: " + err.Error())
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

func (s *Server) InstatiateDefaultGroup() {
	s.Mu.Lock()
	if s.Groups[defaultGroup] == nil {
		s.Groups[defaultGroup] = &Group{
			Name:    defaultGroup,
			Clients: make(map[net.Conn]*Client),
			History: []BroadcastMessage{},
		}
	}
	s.Mu.Unlock()
}

func (s *Server) SetUpNewComerClient(reader *bufio.Reader, conn net.Conn) (*Client, error) {
	name, err := s.SetName(reader, conn)
	if err != nil {
		fmt.Printf("Error: %v", err.Error())
		return nil, err
	}
	s.InstatiateDefaultGroup()
	client := s.registerClient(name, conn)
	// Welcome messages
	client.Conn.Write([]byte("You are now in group: " + defaultGroup + "\n\n"))
	client.Conn.Write([]byte("Type /help to see all available commands.\n\n"))
	s.SendHistory(client, defaultGroup)
	printSuccess(fmt.Sprintf("%s joined [%s] group", client.Name, defaultGroup))
	s.BroadcastToGroup(NewSystemMessage(defaultGroup, fmt.Sprintf("%s has joined our chat\n", client.Name)))
	return client, nil
}
