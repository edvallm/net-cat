package server

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// /name
func (s *Server) ChangeName(client Client, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		client.Conn.Write([]byte("Name cannot be empty.\n"))
		return
	}
	nameTaken := false
	s.Mu.Lock()
	for _, groupClients := range s.Groups {
		for _, other := range groupClients {
			if other.Name == name {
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

	}
	oldName := client.Name
	client.Name = name
	s.Mu.Unlock()
	renameMsg := fmt.Sprintf("[%s] %s changed their name to %s\n",
		time.Now().Format("2006-01-02 15:04:05"), oldName, name)
	group := s.ClientGroups[client.Conn]
	s.broadcastToGroup(renameMsg, group, "namechange")
	appendToLog(group, renameMsg)
}

// /join
func (s *Server) JoinGroup(client Client, groupname string) {
	newGroup := strings.TrimSpace(groupname)
	if newGroup == "" {
		client.Conn.Write([]byte("Group name cannot be empty.\n"))
		return
	}
	s.Mu.Lock()
	oldGroup := s.ClientGroups[client.Conn]
	delete(s.Groups[oldGroup], client.Conn)
	if s.Groups[newGroup] == nil {
		s.Groups[newGroup] = make(map[net.Conn]*Client)
	}
	s.Groups[newGroup][client.Conn] = &client
	s.ClientGroups[client.Conn] = newGroup
	s.Mu.Unlock()
	s.broadcastToGroup(fmt.Sprintf("%s has left the group.\n", client.Name), oldGroup, "system")
	s.broadcastToGroup(fmt.Sprintf("%s has joined the group.\n", client.Name), newGroup, "system")
	// Terminal log
	fmt.Printf("%s moved to group [%s]\n", client.Name, newGroup)
	// Send group history to client
	s.Mu.Lock()
	for _, line := range s.GroupHistory[newGroup] {
		client.Conn.Write([]byte(line))
	}
	s.Mu.Unlock()
}

// /quit
func (s *Server) Quit(client Client) {
	s.Mu.Lock()
	group := s.ClientGroups[client.Conn]
	delete(s.Groups[group], client.Conn)
	delete(s.ClientGroups, client.Conn)
	s.ClientCount--
	leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)
	s.Mu.Unlock()
	s.broadcastToGroup(leaveMsg, group, "system")
	appendToLog(group, leaveMsg)
	client.Conn.Write([]byte("Disconnected from server. Goodbye!\n"))
	client.Conn.Close()
}

// /clear
func (s *Server) Clear(client Client) {
	client.Conn.Write([]byte("\033[3J\033[H\033[2J"))
}

// /who
func (s *Server) Who(client Client) {
	s.Mu.Lock()
	group := s.ClientGroups[client.Conn]
	list := "Users in group [" + group + "]:\n"
	for _, member := range s.Groups[group] {
		list += "- " + member.Name + "\n"
	}
	s.Mu.Unlock()
	client.Conn.Write([]byte(list))
}

// /groups
func (s *Server) GroupList(client Client) {
	s.Mu.Lock()
	groupList := "Available groups:\n"
	for group := range s.Groups {
		groupList += "- " + group + "\n"
	}
	s.Mu.Unlock()
	client.Conn.Write([]byte(groupList))
}

// /whereami
func (s *Server) WhereAmI(client Client) {
	s.Mu.Lock()
	currentGroup := s.ClientGroups[client.Conn]
	s.Mu.Unlock()
	client.Conn.Write([]byte("You are currently in group: " + currentGroup + "\n"))
}

// /help
func (s *Server) Help(client Client) {
	client.Conn.Write([]byte(helpMessage))
}

// Regular message
func (s *Server) Message(client Client, msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fullMsg := fmt.Sprintf("[%s][%s]: %s\n", timestamp, client.Name, msg)
	s.Mu.Lock()
	group := s.ClientGroups[client.Conn]
	s.GroupHistory[group] = append(s.GroupHistory[group], fullMsg)
	appendToLog(group, fullMsg)
	s.Mu.Unlock()
	s.broadcastToGroup(fullMsg, group, "user")
}
