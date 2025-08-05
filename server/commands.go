package server

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// /name
func (s *Server) ChangeName(client *Client, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		client.Conn.Write([]byte("Name cannot be empty.\n"))
		return
	}

	s.Mu.Lock()
	// Check if name already exists in any group
	for _, group := range s.Groups {
		for _, other := range group.Clients {
			if other.Name == name {
				s.Mu.Unlock()
				client.Conn.Write([]byte("Name is already taken.\n"))
				return
			}
		}
	}

	oldName := client.Name
	client.Name = name
	s.Mu.Unlock()

	// Format and broadcast rename message
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	renameMsg := NewNameChangeMessage(client.Group, fmt.Sprintf("[%s] %s changed their name to %s\n", timestamp, oldName, name))
	s.BroadcastToGroup(renameMsg)

	s.Mu.Lock()
	s.Groups[client.Group].History = append(s.Groups[client.Group].History, renameMsg)
	s.Mu.Unlock()

	appendToLog(client.Group, renameMsg.Content)
}

// /join
func (s *Server) JoinGroup(client *Client, groupname string) {
	newGroup := strings.TrimSpace(groupname)
	if newGroup == "" {
		client.Conn.Write([]byte("Group name cannot be empty.\n"))
		return
	}

	s.Mu.Lock()
	oldGroup := client.Group

	if oldGroup == newGroup {
		s.Mu.Unlock()
		client.Conn.Write([]byte("You are already in that group.\n"))
		return
	}

	// Remove from old group
	delete(s.Groups[oldGroup].Clients, client.Conn)

	s.Mu.Unlock()
	// Create new group if it doesn't exist
	s.InstatiateGroup(newGroup)
	s.Mu.Lock()

	// Add to new group
	s.Groups[newGroup].Clients[client.Conn] = client
	client.Group = newGroup
	s.Mu.Unlock()

	// Send group history to client
	s.SendHistory(client, newGroup)

	// Notify groups
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	leaveMsg := NewSystemMessage(oldGroup, fmt.Sprintf("[%s] [%s] has left the chat.\n", timestamp, client.Name))
	joinMsg := NewSystemMessage(newGroup, fmt.Sprintf("[%s] [%s] has joined the group [%s].\n", timestamp, client.Name, newGroup))
	s.BroadcastToGroup(leaveMsg)
	s.BroadcastToGroup(joinMsg)

	// Terminal log
	printInfo(fmt.Sprintf("%s moved to group [%s]", client.Name, newGroup))

	// Append messages to history
	s.Mu.Lock()
	s.Groups[oldGroup].History = append(s.Groups[oldGroup].History, leaveMsg)
	s.Groups[newGroup].History = append(s.Groups[newGroup].History, joinMsg)
	s.Mu.Unlock()

	appendToLog(oldGroup, leaveMsg.Content)
	appendToLog(newGroup, joinMsg.Content)
}

// /quit
func (s *Server) Quit(client *Client, reason string) {
	group := client.Group // capture group before removal

	client.Conn.Write([]byte("Disconnected from server. Goodbye!\n"))
	client.Conn.Close() // close connection before removing

	s.removeClient(client, errors.New(reason))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	leaveMsg := NewSystemMessage(group, fmt.Sprintf("[%s] %s has left the chat.\n", timestamp, client.Name))
	s.BroadcastToGroup(leaveMsg)
	s.Groups[group].History = append(s.Groups[group].History, leaveMsg)

	appendToLog(group, leaveMsg.Content)
}

// /clear
func (s *Server) Clear(client *Client) {
	// Sends ANSI escape sequence to clear terminal screen (compatible with most terminals)
	client.Conn.Write([]byte("\033[3J\033[H\033[2J"))
}

// /who
func (s *Server) Who(client *Client) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	group := client.Group
	list := "Users in group [" + group + "]:\n"
	for _, member := range s.Groups[group].Clients {
		list += "- " + member.Name + "\n"
	}

	client.Conn.Write([]byte(list))
}

// /groups
func (s *Server) GroupList(client *Client) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	groupList := "Available groups:\n"
	for group := range s.Groups {
		groupList += "- " + group + "\n"
	}

	client.Conn.Write([]byte(groupList))
}

// /whereami
func (s *Server) WhereAmI(client *Client) {
	client.Conn.Write([]byte("You are currently in group: " + client.Group + "\n"))
}

// /help
func (s *Server) Help(client *Client) {
	client.Conn.Write([]byte(helpMessage))
}

// Regular message
func (s *Server) Message(client *Client, msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fullMsg := fmt.Sprintf("[%s][%s]: %s\n", timestamp, client.Name, msg)

	s.Mu.Lock()
	group := client.Group
	if s.Groups[group] == nil {
		s.Mu.Unlock()
		return // safety fallback
	}

	bm := BroadcastMessage{
		Group:       group,
		Content:     fullMsg,
		Type:        BroadcastUser,
		SenderColor: client.Color,
	}

	s.Groups[group].History = append(s.Groups[group].History, bm)

	appendToLog(group, fullMsg)

	s.Mu.Unlock()

	senderColor := client.Color
	s.BroadcastToGroup(NewUserMessage(group, fullMsg, senderColor))
}
