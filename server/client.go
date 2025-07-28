package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	var name string
	for {
		conn.Write([]byte(welcomeMessage))
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("error reading name:", err)
			return
		}
		name = strings.TrimSpace(input)
		if name == "" {
			continue
		}

		// Check if name already exists in any group
		s.Mu.Lock()
		nameTaken := false
		for _, groupClients := range s.Groups {
			for _, existingClient := range groupClients {
				if existingClient.Name == name {
					nameTaken = true
					break
				}
			}
			if nameTaken {
				break
			}
		}
		s.Mu.Unlock()

		if nameTaken {
			conn.Write([]byte("⚠️ This name is already taken. Please choose another one:\n"))
			continue
		}

		break // accepted name

	}

	// Default group
	groupName := "general"

	s.Mu.Lock()
	if s.Groups[groupName] == nil {
		s.Groups[groupName] = make(map[net.Conn]*Client)
	}
	client := &Client{Conn: conn, Name: name}
	s.Groups[groupName][conn] = client
	s.ClientGroups[conn] = groupName
	s.ClientCount++
	s.Mu.Unlock()

	// Welcome messages
	client.Conn.Write([]byte("You are now in group: " + groupName + "\n\n"))
	client.Conn.Write([]byte("Type /help to see all available commands.\n\n"))

	// Send chat history of the group
	s.Mu.Lock()
	for _, line := range s.GroupHistory[groupName] {
		client.Conn.Write([]byte(line))
	}
	s.Mu.Unlock()

	fmt.Printf("%s joined [%s] group\n", client.Name, groupName)
	s.broadcastToGroup(fmt.Sprintf("%s has joined our chat...\n", client.Name), groupName)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("%s has left the chat\n", client.Name)
			s.Mu.Lock()
			group := s.ClientGroups[conn]
			delete(s.Groups[group], conn)
			delete(s.ClientGroups, conn)
			s.ClientCount--
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			s.broadcastToGroup(leaveMsg, group)
			appendToLog(group, leaveMsg)

			s.Mu.Unlock()
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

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
			s.ChangeName(*client, newNickname)
		case joinCommand:
			s.JoinGroup(*client, groupToJoin)
		case groupsCommand:
			s.GroupList(*client)
		case whoCommand:
			s.Who(*client)
		case whereAmICommand:
			s.WhereAmI(*client)
		case clearCommand:
			s.Clear(*client)
		case helpCommand:
			s.Help(*client)
		case quitCommand:
			s.Quit(*client)
		default:
			s.Message(*client, msg)
		}
	}
}
