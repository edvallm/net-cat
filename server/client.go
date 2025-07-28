package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func handleClient(conn net.Conn) {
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
		mu.Lock()
		nameTaken := false
		for _, groupClients := range groups {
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
		mu.Unlock()

		if nameTaken {
			conn.Write([]byte("⚠️ This name is already taken. Please choose another one:\n"))
			continue
		}

		break // accepted name

	}

	// Default group
	groupName := "general"

	mu.Lock()
	if groups[groupName] == nil {
		groups[groupName] = make(map[net.Conn]*Client)
	}
	client := &Client{Conn: conn, Name: name}
	groups[groupName][conn] = client
	clientGroups[conn] = groupName
	clientCount++
	mu.Unlock()

	// Welcome messages
	client.Conn.Write([]byte("✅ You are now in group: " + groupName + "\n\n"))
	client.Conn.Write([]byte("Type /help to see all available commands.\n\n"))

	// Send chat history of the group
	mu.Lock()
	for _, line := range groupHistory[groupName] {
		client.Conn.Write([]byte(line))
	}
	mu.Unlock()

	fmt.Printf("%s joined [%s] group\n", client.Name, groupName)
	broadcastToGroup(fmt.Sprintf("%s has joined our chat...\n", client.Name), groupName)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("%s has left the chat\n", client.Name)
			mu.Lock()
			group := clientGroups[conn]
			delete(groups[group], conn)
			delete(clientGroups, conn)
			clientCount--
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			broadcastToGroup(leaveMsg, group)
			appendToLog(group, leaveMsg)

			mu.Unlock()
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
			mu.Lock()
			for _, groupClients := range groups {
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
				mu.Unlock()
				client.Conn.Write([]byte("Name is already taken.\n"))
				continue
			}
			oldName := client.Name
			client.Name = newName
			mu.Unlock()

			renameMsg := fmt.Sprintf("[%s] %s changed their name to %s\n",
				time.Now().Format("2006-01-02 15:04:05"), oldName, newName)
			group := clientGroups[conn]
			broadcastToGroup(renameMsg, group)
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
			mu.Lock()
			oldGroup := clientGroups[conn]
			delete(groups[oldGroup], conn)

			if groups[newGroup] == nil {
				groups[newGroup] = make(map[net.Conn]*Client)
			}
			groups[newGroup][conn] = client
			clientGroups[conn] = newGroup
			mu.Unlock()

			broadcastToGroup(fmt.Sprintf("%s has left the group.\n", client.Name), oldGroup)
			broadcastToGroup(fmt.Sprintf("%s has joined the group.\n", client.Name), newGroup)

			// ✅ Terminal log
			fmt.Printf("%s moved to group [%s]\n", client.Name, newGroup)

			// Send group history to client
			mu.Lock()
			for _, line := range groupHistory[newGroup] {
				client.Conn.Write([]byte(line))
			}
			mu.Unlock()
			continue
		}

		// 🔁 /groups
		if msg == "/groups" {
			mu.Lock()
			groupList := "Available groups:\n"
			for group := range groups {
				groupList += "- " + group + "\n"
			}
			mu.Unlock()
			client.Conn.Write([]byte(groupList))
			continue
		}

		// 🔁 /whereami
		if msg == "/whereami" {
			mu.Lock()
			currentGroup := clientGroups[conn]
			mu.Unlock()
			client.Conn.Write([]byte("You are currently in group: " + currentGroup + "\n"))
			continue
		}

		// 🔁 /who
		if msg == "/who" {
			mu.Lock()
			group := clientGroups[conn]
			list := "Users in group [" + group + "]:\n"
			for _, member := range groups[group] {
				list += "- " + member.Name + "\n"
			}
			mu.Unlock()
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
			client.Conn.Write([]byte("\033[H\033[2J")) // clear screen
			continue
		}

		// 🔁 /quit
		if msg == "/quit" {
			mu.Lock()
			group := clientGroups[conn]
			delete(groups[group], conn)
			delete(clientGroups, conn)
			clientCount--
			leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
			broadcastToGroup(leaveMsg, group)
			appendToLog(group, leaveMsg)
			mu.Unlock()

			client.Conn.Write([]byte("👋 Disconnected from server. Goodbye!\n"))
			return
		}

		// 🔁 Regular message
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		fullMsg := fmt.Sprintf("[%s][%s]: %s\n", timestamp, client.Name, msg)

		mu.Lock()
		group := clientGroups[conn]
		groupHistory[group] = append(groupHistory[group], fullMsg)
		appendToLog(group, fullMsg)
		mu.Unlock()

		broadcastToGroup(fullMsg, group)
	}
}
