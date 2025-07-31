package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(ClearScreen))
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

	// Default group
	groupName := "general"

	s.Mu.Lock()
	if s.Groups[groupName] == nil {
		s.Groups[groupName] = make(map[net.Conn]*Client)
	}

	colorIndex := s.ClientCount % len(userColors)

	clientColor := userColors[colorIndex]

	client := &Client{
		Conn:  conn,
		Name:  name,
		Color: userColors[colorIndex],
	}

	s.UserColors[name] = clientColor
	s.Groups[groupName][conn] = client
	s.ClientGroups[conn] = groupName
	s.ClientCount++
	s.Mu.Unlock()

	// Welcome messages
	client.Conn.Write([]byte("You are now in group: " + groupName + "\n\n"))
	client.Conn.Write([]byte("Type /help to see all available commands.\n\n"))

	s.SendHistory(client, groupName)

	printSuccess(fmt.Sprintf("%s joined [%s] group", client.Name, groupName))
	s.broadcastToGroup(fmt.Sprintf("%s has joined our chat\n", client.Name), groupName, "system")

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		s.ParseMessageOrCommand(*client, msg)
	}
}

func (s *Server) HandleDisconnect(client Client, conn net.Conn) {
	printWarning(fmt.Sprintf("%s has left the chat", client.Name))
	s.Mu.Lock()
	group := s.ClientGroups[conn]
	delete(s.Groups[group], conn)
	delete(s.ClientGroups, conn)
	s.ClientCount--
	leaveMsg := fmt.Sprintf("%s has left our chat\n", client.Name)
	s.Mu.Unlock()
	s.broadcastToGroup(leaveMsg, group, "system")
	appendToLog(group, leaveMsg)
}

func (s *Server) IsNameTaken(name string) bool {
	// Check if name already exists in any group
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for _, groupClients := range s.Groups {
		for _, existingClient := range groupClients {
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
	for _, line := range s.GroupHistory[groupName] {
		if s.Color {
			// if we find a prefix "[timestamp][name]: "
			if idx := strings.Index(line, "]: "); idx >= 0 {
				idx += 3 // include the "]: "
				prefix := line[:idx]
				rest := line[idx:]
				// figure out who sent it
				sender := extractNameFromMessage(line)
				senderColor := findClientColor(sender, s)
				if senderColor == "" {
					senderColor = ColorYellow
				}
				// write colored prefix + uncolored message
				client.Conn.Write([]byte(senderColor + prefix + ColorReset + rest))
				continue
			}
		}
		// fallback: just write raw line
		client.Conn.Write([]byte(line))
	}
	s.Mu.Unlock()
}

func (s *Server) ParseMessageOrCommand(client Client, msg string) {
	newNickname, nameCommand := strings.CutPrefix(msg, "/name ")
	groupToJoin, joinCommand := strings.CutPrefix(msg, "/join ")
	_, groupsCommand := strings.CutPrefix(msg, "/groups")
	_, whereAmICommand := strings.CutPrefix(msg, "/whereami")
	_, whoCommand := strings.CutPrefix(msg, "/who")
	_, helpCommand := strings.CutPrefix(msg, "/help")
	_, clearCommand := strings.CutPrefix(msg, "/clear")
	_, quitCommand := strings.CutPrefix(msg, "/quit")
	switch {
	case nameCommand:
		s.ChangeName(client, newNickname)
	case joinCommand:
		s.JoinGroup(client, groupToJoin)
	case groupsCommand:
		s.GroupList(client)
	case whoCommand:
		s.Who(client)
	case whereAmICommand:
		s.WhereAmI(client)
	case clearCommand:
		s.Clear(client)
	case helpCommand:
		s.Help(client)
	case quitCommand:
		s.Quit(client)
	default:
		s.Message(client, msg)
	}
}
