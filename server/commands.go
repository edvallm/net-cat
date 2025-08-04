package server

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// /name
func (s *Server) ChangeName(client *Client, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		safeWrite(client.Conn, "Name cannot be empty.\n")
		return
	}

	s.Mu.Lock()
	// Check if name already exists in any group
	for _, group := range s.Groups {
		for _, other := range group.Clients {
			if other.Name == name {
				s.Mu.Unlock()
				safeWrite(client.Conn, "Name is already taken.\n")
				return
			}
		}
	}

	oldName := client.Name
	client.Name = name
	s.Mu.Unlock()

	// Format and broadcast rename message
	renameMsg := fmt.Sprintf("[%s] %s changed their name to %s\n",
		time.Now().Format("2006-01-02 15:04:05"), oldName, name)

	s.BroadcastToGroup(NewNameChangeMessage(client.Group, renameMsg))

	safeGo(func() {
		appendToLog(client.Group, renameMsg)
	})
}

// /join
func (s *Server) JoinGroup(client *Client, groupname string) {

	newGroup := strings.TrimSpace(groupname)
	if newGroup == "" {
		safeWrite(client.Conn, "Group name cannot be empty.\n\n")
		return
	}

	s.Mu.Lock()
	oldGroup := client.Group

	if oldGroup == newGroup {
		s.Mu.Unlock()
		safeWrite(client.Conn, "You are already in that group.\n\n")
		return
	}

	// Remove from old group
	delete(s.Groups[oldGroup].Clients, client.Conn)

	// Create new group if it doesn't exist
	if s.Groups[newGroup] == nil {
		s.Groups[newGroup] = &Group{
			Name:    newGroup,
			Clients: make(map[net.Conn]*Client),
			History: []string{},
		}
	}

	// Add to new group
	s.Groups[newGroup].Clients[client.Conn] = client
	client.Group = newGroup
	s.Mu.Unlock()

	// Notify groups
	s.BroadcastToGroup(NewSystemMessage(oldGroup, fmt.Sprintf("%s has left the group.\n", client.Name)))
	s.BroadcastToGroup(NewSystemMessage(newGroup, fmt.Sprintf("%s has joined the group [%s].\n", client.Name, newGroup)))

	// Terminal log
	fmt.Printf("%s moved to group [%s]\n", client.Name, newGroup)

	// Send group history to client
	s.SendHistory(client, newGroup)
}

// /quit
func (s *Server) Quit(client *Client) {
	group := client.Group

	// Send a disconnect control message to the client
	// This allows GUI/CLI clients to gracefully exit on their side
	safeWrite(client.Conn, "Bye bye\n")

	// Small delay to ensure the client receives the message before closing the connection
	time.Sleep(50 * time.Millisecond)

	// Close the connection
	client.Conn.Close()

	// Remove the client from internal server structures
	s.removeClient(client, fmt.Errorf("client issued /quit"))

	// Broadcast to the group that the client has left
	leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
	s.BroadcastToGroup(NewSystemMessage(group, leaveMsg))

	// Append to log asynchronously
	safeGo(func() {
		appendToLog(group, leaveMsg)
	})

}

// /clear
func (s *Server) Clear(client *Client) {
	// Sends ANSI escape sequence to clear terminal screen (compatible with most terminals)
	safeWrite(client.Conn, "\033[3J\033[H\033[2J")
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

	safeWrite(client.Conn, list)
}

// /groups
func (s *Server) GroupList(client *Client) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	groupList := "Available groups:\n"
	for group := range s.Groups {
		groupList += "- " + group + "\n"
	}

	safeWrite(client.Conn, groupList)
}

// /whereami
func (s *Server) WhereAmI(client *Client) {
	safeWrite(client.Conn, "You are currently in group: "+client.Group+"\n")
}

// /help
func (s *Server) Help(client *Client) {
	safeWrite(client.Conn, helpMessage)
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
	s.Groups[group].History = append(s.Groups[group].History, fullMsg)

	safeGo(func() {
		appendToLog(group, fullMsg)
	})

	s.Mu.Unlock()

	senderColor := client.Color
	s.BroadcastToGroup(NewUserMessage(group, fullMsg, senderColor))
}
