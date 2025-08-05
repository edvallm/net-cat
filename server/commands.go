package server

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// /name
func (s *server) changeName(client *client, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		client.conn.Write([]byte("Name cannot be empty.\n"))
		return
	}

	s.mu.Lock()
	// Check if name already exists in any group
	for _, group := range s.groups {
		for _, other := range group.clients {
			if other.name == name {
				s.mu.Unlock()
				client.conn.Write([]byte("Name is already taken.\n"))
				return
			}
		}
	}

	oldName := client.name
	client.name = name
	s.mu.Unlock()

	// Format and broadcast rename message
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	renameMsg := newNameChangeMessage(client.group, fmt.Sprintf("[%s] %s changed their name to %s\n", timestamp, oldName, name))
	s.broadcastToGroup(renameMsg)

	s.mu.Lock()
	s.groups[client.group].history = append(s.groups[client.group].history, renameMsg)
	s.mu.Unlock()

	appendToLog(client.group, renameMsg.content)
}

// /join
func (s *server) joinGroup(client *client, groupname string) {
	newGroup := strings.TrimSpace(groupname)
	if newGroup == "" {
		client.conn.Write([]byte("Group name cannot be empty.\n"))
		return
	}

	s.mu.Lock()
	oldGroup := client.group

	if oldGroup == newGroup {
		s.mu.Unlock()
		client.conn.Write([]byte("You are already in that group.\n"))
		return
	}

	// Remove from old group
	delete(s.groups[oldGroup].clients, client.conn)

	s.mu.Unlock()
	// Create new group if it doesn't exist
	s.instatiateGroup(newGroup)
	s.mu.Lock()

	// Add to new group
	s.groups[newGroup].clients[client.conn] = client
	client.group = newGroup
	s.mu.Unlock()

	// Send group history to client
	s.sendHistory(client, newGroup)

	// Notify groups
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	leaveMsg := newSystemMessage(oldGroup, fmt.Sprintf("[%s] [%s] has left the chat.\n", timestamp, client.name))
	joinMsg := newSystemMessage(newGroup, fmt.Sprintf("[%s] [%s] has joined the group [%s].\n", timestamp, client.name, newGroup))
	s.broadcastToGroup(leaveMsg)
	s.broadcastToGroup(joinMsg)

	// Terminal log
	printInfo(fmt.Sprintf("%s moved to group [%s]", client.name, newGroup))

	// Append messages to history
	s.mu.Lock()
	s.groups[oldGroup].history = append(s.groups[oldGroup].history, leaveMsg)
	s.groups[newGroup].history = append(s.groups[newGroup].history, joinMsg)
	s.mu.Unlock()

	appendToLog(oldGroup, leaveMsg.content)
	appendToLog(newGroup, joinMsg.content)
}

// /quit
func (s *server) Quit(client *client, reason string) {
	group := client.group // capture group before removal

	client.conn.Write([]byte("Disconnected from server. Goodbye!\n"))
	client.conn.Close() // close connection before removing

	s.removeClient(client, errors.New(reason))

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	leaveMsg := newSystemMessage(group, fmt.Sprintf("[%s] %s has left the chat.\n", timestamp, client.name))
	s.broadcastToGroup(leaveMsg)
	s.groups[group].history = append(s.groups[group].history, leaveMsg)

	appendToLog(group, leaveMsg.content)
}

// /clear
func (s *server) clear(client *client) {
	// Sends ANSI escape sequence to clear terminal screen (compatible with most terminals)
	client.conn.Write([]byte(clearScreen))
}

// /who
func (s *server) who(client *client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	group := client.group
	list := "Users in group [" + group + "]:\n"
	for _, member := range s.groups[group].clients {
		list += "- " + member.name + "\n"
	}

	client.conn.Write([]byte(list))
}

// /groups
func (s *server) groupList(client *client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	groupList := "Available groups:\n"
	for group := range s.groups {
		groupList += "- " + group + "\n"
	}

	client.conn.Write([]byte(groupList))
}

// /whereami
func (s *server) whereAmI(client *client) {
	client.conn.Write([]byte("You are currently in group: " + client.group + "\n"))
}

// /help
func (s *server) help(client *client) {
	client.conn.Write([]byte(helpMessage))
}

// Regular message
func (s *server) message(client *client, msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fullMsg := fmt.Sprintf("[%s][%s]: %s\n", timestamp, client.name, msg)

	s.mu.Lock()
	group := client.group
	if s.groups[group] == nil {
		s.mu.Unlock()
		return // safety fallback
	}

	bm := broadcastMessage{
		group:       group,
		content:     fullMsg,
		messageType: broadcastUser,
		SenderColor: client.color,
	}

	s.groups[group].history = append(s.groups[group].history, bm)

	appendToLog(group, fullMsg)

	s.mu.Unlock()

	senderColor := client.color
	s.broadcastToGroup(newUserMessage(group, fullMsg, senderColor))
}
