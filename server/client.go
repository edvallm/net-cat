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
	//conn.Write([]byte(ClearScreen))
	conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(conn)

	var name string
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			printError("error reading name: " + err.Error())
			return
		}
		name = strings.TrimSpace(input)
		if name == "" {
			continue
		}
		if s.IsNameTaken(name) {
			conn.Write([]byte("This name is already taken. Please choose another one: "))
			continue
		}
		break
	}

	groupName := defaultGroup

	s.Mu.Lock()
	// Ensure the group exists
	if s.Groups[groupName] == nil {
		s.Groups[groupName] = &Group{
			Name:    groupName,
			Clients: make(map[net.Conn]*Client),
			History: []string{},
		}
	}

	// Assign color based on count of existing clients
	client := s.registerClient(name, conn)
	s.Mu.Unlock()

	// Welcome messages
	safeWrite(client.Conn, "You are now in group: "+groupName+"\n\n")
	safeWrite(client.Conn, "Type /help to see all available commands.\n\n")

	s.SendHistory(client, groupName)

	printSuccess(fmt.Sprintf("%s joined [%s] group", client.Name, groupName))
	s.BroadcastToGroup(NewSystemMessage(groupName, fmt.Sprintf("%s has joined our chat\n", client.Name)))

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

	safeGo(func() {
		appendToLog(groupName, leaveMsg)
	})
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
	// Copy history so we can release the lock before writing to the connection
	history := append([]string(nil), group.History...)
	s.Mu.Unlock()

	for _, line := range history {
		if s.Color {
			if idx := strings.Index(line, "]: "); idx >= 0 {
				idx += 3
				prefix := line[:idx]
				rest := line[idx:]
				sender := extractNameFromMessage(line)
				senderClient := s.findClientByName(sender)
				senderColor := ColorYellow
				if senderClient != nil {
					senderColor = senderClient.Color
				}
				client.Conn.Write([]byte(senderColor + prefix + ColorReset + rest))
				safeWrite(client.Conn, senderColor+prefix+ColorReset+rest)

				continue
			}
		}
		safeWrite(client.Conn, line)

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
