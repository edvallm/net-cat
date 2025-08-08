package server

import (
	"errors"
	"fmt"
	"strings"
)

// /name
func (s *server) changeNameCommand(client *client, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		client.conn.Write([]byte("Name cannot be empty.\n"))
		return
	}

	if s.isNameTaken(name) {
		client.conn.Write([]byte("Name is already taken.\n"))
		return
	}

	s.mu.Lock()
	oldName := client.name
	client.name = name
	s.mu.Unlock()

	// Format and broadcast rename message
	renameMsg := nameChangeMessage{
		group:     client.group.name,
		timestamp: getTimestamp(),
		oldName:   oldName,
		newName:   client.name,
	}
	s.broadcastMessage(renameMsg)

	s.mu.Lock()
	s.groups[client.group].history = append(s.groups[client.group].history, renameMsg)
	s.mu.Unlock()

	appendToLog(renameMsg)
}

// /join
func (s *server) joinGroupCommand(client *client, groupname string) {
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
	s.sendHistory(client)

	// Notify groups
	leaveMsg := systemMessage{
		group:     oldGroup,
		content:   fmt.Sprintf("[%s] has left the group.", client.name),
		timestamp: getTimestamp(),
	}
	joinMsg := systemMessage{
		group:     newGroup,
		content:   fmt.Sprintf("[%s] has joined the group [%s].", client.name, newGroup),
		timestamp: getTimestamp(),
	}
	s.broadcastMessage(leaveMsg)
	s.broadcastMessage(joinMsg)

	// Terminal log
	printInfo(fmt.Sprintf("%s moved to group [%s]", client.name, newGroup))

	// Append messages to history
	s.mu.Lock()
	s.groups[oldGroup].history = append(s.groups[oldGroup].history, leaveMsg)
	s.groups[newGroup].history = append(s.groups[newGroup].history, joinMsg)
	s.mu.Unlock()

	appendToLog(leaveMsg)
	appendToLog(joinMsg)
}

// /quit
func (s *server) quitCommand(client *client, reason string) {
	if client == nil {
		return
	}
	group := client.group // capture group before removal

	client.conn.Write([]byte("Disconnected from server. Goodbye!\n"))
	client.conn.Close() // close connection before removing

	s.removeClient(client, errors.New(reason))

	leaveMsg := systemMessage{
		group:     group.name,
		content:   fmt.Sprintf("%s has left the chat.", client.name),
		timestamp: getTimestamp(),
	}
	s.broadcastMessage(leaveMsg)
	s.groups[group].history = append(s.groups[group].history, leaveMsg)


	appendToLog(leaveMsg)
}

// /clear
func (s *server) clearScreenCommand(client *client) {
	// Sends ANSI escape sequence to clear terminal screen (compatible with most terminals)
	client.conn.Write([]byte(clearScreen))
}

// /who
func (s *server) whoCommand(client *client) {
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
func (s *server) groupListCommand(client *client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	groupList := "Available groups:\n"
	for group := range s.groups {
		groupList += "- " + group + "\n"
	}

	client.conn.Write([]byte(groupList))
}

// /whereami
func (s *server) whereAmICommand(client *client) {
	client.conn.Write([]byte("You are currently in group: " + client.group + "\n"))
}

// /help
func (s *server) helpCommand(client *client) {
	client.conn.Write([]byte(helpMessage))
}

// Regular message
func (s *server) messageCommand(client *client, msg string) {
	s.mu.Lock()
	group := client.group
	if s.groups[group] == nil {
		s.mu.Unlock()
		return
	}
	bm := userMessage{
		group:       group.name,
		content:     msg,
		timestamp:   getTimestamp(),
		clientName:  client.name,
		clientColor: client.color,
	}
	s.groups[group].history = append(s.groups[group].history, bm)
	appendToLog(bm)
	s.mu.Unlock()
	s.broadcastMessage(bm)
}
