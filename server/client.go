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

		// 🔍 Check if name already exists in any group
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
	client.Conn.Write([]byte("✅ You are now in group: " + groupName + "\n\n"))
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

		// 🔁 /name
		if strings.HasPrefix(msg, "/name ") {
			newName := strings.TrimSpace(strings.TrimPrefix(msg, "/name "))
			if newName == "" {
				client.Conn.Write([]byte("Name cannot be empty.\n"))
				continue
			}
			nameTaken := false
			s.Mu.Lock()
			for _, groupClients := range s.Groups {
				for _, other := range groupClients {
					if other.Name == newName {
						nameTaken = true
						break
					}
				}
				if nameTaken {
					break
				}
			}
			if nameTaken {
				s.Mu.Unlock()
				client.Conn.Write([]byte("Name is already taken.\n"))
				continue
			}
			oldName := client.Name
			client.Name = newName
			s.Mu.Unlock()

			renameMsg := fmt.Sprintf("[%s] %s changed their name to %s\n",
				time.Now().Format("2006-01-02 15:04:05"), oldName, newName)
			group := s.ClientGroups[conn]
			s.broadcastToGroup(renameMsg, group)
			appendToLog(group, renameMsg)

			continue
		}

		// 🔁 /join
		if strings.HasPrefix(msg, "/join ") {
			newGroup := strings.TrimSpace(strings.TrimPrefix(msg, "/join "))
			if newGroup == "" {
				client.Conn.Write([]byte("Group name cannot be empty.\n"))
				continue
			}
			s.Mu.Lock()
			oldGroup := s.ClientGroups[conn]
			delete(s.Groups[oldGroup], conn)

			if s.Groups[newGroup] == nil {
				s.Groups[newGroup] = make(map[net.Conn]*Client)
			}
			s.Groups[newGroup][conn] = client
			s.ClientGroups[conn] = newGroup
			s.Mu.Unlock()

			s.broadcastToGroup(fmt.Sprintf("%s has left the group.\n", client.Name), oldGroup)
			s.broadcastToGroup(fmt.Sprintf("%s has joined the group.\n", client.Name), newGroup)

			// ✅ Terminal log
			fmt.Printf("%s moved to group [%s]\n", client.Name, newGroup)

			// Send group history to client
			s.Mu.Lock()
			for _, line := range s.GroupHistory[newGroup] {
				client.Conn.Write([]byte(line))
			}
			s.Mu.Unlock()
			continue
		}

		// 🔁 /groups
		if msg == "/groups" {
			s.Mu.Lock()
			groupList := "Available groups:\n"
			for group := range s.Groups {
				groupList += "- " + group + "\n"
			}
			s.Mu.Unlock()
			client.Conn.Write([]byte(groupList))
			continue
		}

		// 🔁 /whereami
		if msg == "/whereami" {
			s.Mu.Lock()
			currentGroup := s.ClientGroups[conn]
			s.Mu.Unlock()
			client.Conn.Write([]byte("You are currently in group: " + currentGroup + "\n"))
			continue
		}

		// 🔁 /who
		if msg == "/who" {
			s.Mu.Lock()
			group := s.ClientGroups[conn]
			list := "Users in group [" + group + "]:\n"
			for _, member := range s.Groups[group] {
				list += "- " + member.Name + "\n"
			}
			s.Mu.Unlock()
			client.Conn.Write([]byte(list))
			continue
		}

		// 🔁 /help
		if msg == "/help" {
			client.Conn.Write([]byte(helpMessage))
			continue
		}

		// 🔁 /clear
		if msg == "/clear" {
			client.Conn.Write([]byte("\033[3J\033[H\033[2J"))
			// clear screen
			continue
		}

		// 🔁 /quit
		if msg == "/quit" {
			s.Mu.Lock()
			group := s.ClientGroups[conn]
			delete(s.Groups[group], conn)
			delete(s.ClientGroups, conn)
			s.ClientCount--
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			s.Mu.Unlock()
			s.broadcastToGroup(leaveMsg, group)
			appendToLog(group, leaveMsg)

			client.Conn.Write([]byte("👋 Disconnected from server. Goodbye!\n"))
			return
		}

		// 🔁 Regular message
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		fullMsg := fmt.Sprintf("[%s][%s]: %s\n", timestamp, client.Name, msg)

		s.Mu.Lock()
		group := s.ClientGroups[conn]
		s.GroupHistory[group] = append(s.GroupHistory[group], fullMsg)
		appendToLog(group, fullMsg)
		s.Mu.Unlock()

		s.broadcastToGroup(fullMsg, group)
	}
}
