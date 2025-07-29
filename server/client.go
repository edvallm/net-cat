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
			printError("error reading name: " + err.Error())
			return
		}
		name = strings.TrimSpace(input)
		if name == "" {
			continue
		}

		// Check if name already exists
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

	// Welcome
	client.Conn.Write([]byte("✅ You are now in group: " + groupName + "\n\n"))
	client.Conn.Write([]byte("Type /help to see all available commands.\n\n"))

	// Send chat history for the group, preserving each user's color on the prefix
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

	printSuccess(fmt.Sprintf("%s joined [%s] group", client.Name, groupName))
	s.broadcastToGroup(fmt.Sprintf("%s has joined our chat...\n", client.Name), groupName, "system")

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			printWarning(fmt.Sprintf("%s has left the chat", client.Name))
			s.Mu.Lock()
			group := s.ClientGroups[conn]
			delete(s.Groups[group], conn)
			delete(s.ClientGroups, conn)
			s.ClientCount--
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			s.Mu.Unlock()
			s.broadcastToGroup(leaveMsg, group, "system")
			appendToLog(group, leaveMsg)
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

		switch {
		case strings.HasPrefix(msg, "/name "):
			newName := strings.TrimSpace(strings.TrimPrefix(msg, "/name "))
			if newName == "" {
				client.Conn.Write([]byte("Name cannot be empty.\n"))
				break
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
				break
			}
			oldName := client.Name
			client.Name = newName
			s.Mu.Unlock()

			renameMsg := fmt.Sprintf("[%s] %s changed their name to %s\n",
				time.Now().Format("2006-01-02 15:04:05"), oldName, newName)
			group := s.ClientGroups[conn]
			s.broadcastToGroup(renameMsg, group, "namechange")
			appendToLog(group, renameMsg)

		case strings.HasPrefix(msg, "/join "):
			newGroup := strings.TrimSpace(strings.TrimPrefix(msg, "/join "))
			if newGroup == "" {
				client.Conn.Write([]byte("Group name cannot be empty.\n"))
				break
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

			s.broadcastToGroup(fmt.Sprintf("%s has left the group.\n", client.Name), oldGroup, "system")
			s.broadcastToGroup(fmt.Sprintf("%s has joined the group.\n", client.Name), newGroup, "system")
			printInfo(fmt.Sprintf("%s moved to group [%s]", client.Name, newGroup))

			// ─── Send colored history after a /join ───────────────────────────────────────
			s.Mu.Lock()
			for _, line := range s.GroupHistory[newGroup] {
				if s.Color {
					// find the end of the prefix "[timestamp][name]: "
					if idx := strings.Index(line, "]: "); idx >= 0 {
						idx += 3 // include "]: "
						prefix := line[:idx]
						rest := line[idx:]

						// extract sender's name and lookup their global color
						sender := extractNameFromMessage(line)
						senderColor := findClientColor(sender, s)
						if senderColor == "" {
							senderColor = ColorYellow
						}

						// write the colored prefix + uncolored message
						client.Conn.Write([]byte(
							senderColor + prefix + ColorReset + rest,
						))
						continue
					}
				}

				// fallback: plain history line
				client.Conn.Write([]byte(line))
			}
			s.Mu.Unlock()

		case msg == "/groups":
			s.Mu.Lock()
			groupList := "Available groups:\n"
			for group := range s.Groups {
				groupList += "- " + group + "\n"
			}
			s.Mu.Unlock()
			client.Conn.Write([]byte(groupList))

		case msg == "/whereami":
			s.Mu.Lock()
			currentGroup := s.ClientGroups[conn]
			s.Mu.Unlock()
			client.Conn.Write([]byte("You are currently in group: " + currentGroup + "\n"))

		case msg == "/who":
			s.Mu.Lock()
			group := s.ClientGroups[conn]
			list := "Users in group [" + group + "]:\n"
			for _, member := range s.Groups[group] {
				list += "- " + member.Name + "\n"
			}
			s.Mu.Unlock()
			client.Conn.Write([]byte(list))

		case msg == "/help":
			client.Conn.Write([]byte(helpMessage))

		case msg == "/clear":
			client.Conn.Write([]byte(ClearScreen))

		case msg == "/quit":
			s.Mu.Lock()
			group := s.ClientGroups[conn]

			// Remove from server state
			delete(s.Groups[group], conn)
			delete(s.ClientGroups, conn)
			s.ClientCount--
			s.Mu.Unlock()

			// 1) Broadcast to the group
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			s.broadcastToGroup(leaveMsg, group, "system")
			appendToLog(group, leaveMsg)

			// 2) **Log on the SERVER's console** so you see it in your terminal
			printInfo(fmt.Sprintf("%s disconnected (quit)", client.Name))

			// 3) Tell the client goodbye, then return
			client.Conn.Write([]byte("👋 Disconnected from server. Goodbye!\n"))
			return

		default:
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			group := s.ClientGroups[conn]
			prefix := fmt.Sprintf("[%s][%s]:", timestamp, client.Name)
			logLine := prefix + " " + msg + "\n"

			s.Mu.Lock()
			s.GroupHistory[group] = append(s.GroupHistory[group], logLine)
			appendToLog(group, logLine)
			s.Mu.Unlock()

			s.broadcastToGroup(prefix+" "+msg+"\n", group, "user")
		}
	}
}
