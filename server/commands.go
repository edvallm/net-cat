package server

import (
	"errors"
	"fmt"
	"strings"
)

// /name
func (s *server) changeNameCommand(client *client, name string) {
	name = strings.TrimSpace(name)
	err := s.validateName(name)
	if err != nil {
		client.conn.Write([]byte(err.Error() + "\n"))
		return
	}

	s.mu.Lock()
	oldName := client.name
	client.name = name
	s.mu.Unlock()

	// Format and broadcast rename message
	renameMsg := nameChangeMessage{
		group:     client.group,
		timestamp: getTimestamp(),
		oldName:   oldName,
		newName:   client.name,
	}
	s.sendAndSave(renameMsg)
}

// /join
func (s *server) joinGroupCommand(client *client, groupname string) {
	newGroup := strings.TrimSpace(groupname)
	if len([]rune(newGroup)) > maxGroupLength {
		client.conn.Write([]byte(fmt.Sprintf("Group name cannot be more than %d characters.\n", maxGroupLength)))
		return
	}
	if newGroup == "" {
		client.conn.Write([]byte("Group name cannot be empty.\n"))
		return
	}

	oldGroup := client.getGroup()

	if oldGroup == newGroup {
		client.conn.Write([]byte("You are already in that group.\n"))
		return
	}

	// Remove from old group
	s.removeClientFromGroup(client.conn, oldGroup)

	// Create new group if it doesn't exist
	s.instatiateGroup(newGroup)

	// Add to new group
	s.joinClientToGroup(client, newGroup)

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

	// Terminal log
	printInfo(fmt.Sprintf("%s moved to group [%s]", client.name, newGroup))

	s.sendAndSave(leaveMsg)
	s.sendAndSave(joinMsg)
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
		group:     group,
		content:   fmt.Sprintf("%s has left the chat.", client.name),
		timestamp: getTimestamp(),
	}
	s.sendAndSave(leaveMsg)
}

// /clear
func (c *client) clearScreenCommand() {
	// Sends ANSI escape sequence to clear terminal screen (compatible with most terminals)
	c.conn.Write([]byte(clearScreen))
}

// /who
func (s *server) whoCommand(client *client) {
	group := s.getGroup(client.group)
	list := "Users in group [" + group.name + "]:\n"
	for _, member := range group.clients {
		list += "- " + member.name + "\n"
	}
	client.conn.Write([]byte(list))
}

// /groups
func (s *server) groupListCommand(client *client) {
	groups := s.getGroups()

	groupList := "Available groups:\n"
	for _, group := range groups {
		groupList += "- " + group.name + "\n"
	}

	client.conn.Write([]byte(groupList))
}

// /whereami
func (c *client) whereAmICommand() {
	c.conn.Write([]byte("You are currently in group: " + c.group + "\n"))
}

// /help
func (c *client) helpCommand() {
	c.conn.Write([]byte(helpMessage))
}

// Regular message
func (s *server) messageCommand(client *client, msg string) {
	group := s.getGroup(client.group)
	bm := userMessage{
		group:       group.name,
		content:     msg,
		timestamp:   getTimestamp(),
		clientName:  client.name,
		clientColor: client.color,
	}
	s.sendAndSave(bm)
}
