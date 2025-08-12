package server

import (
	"fmt"
	"net"
	"time"
)

type userError struct {
	content string
	isError bool
}


func printInfo(msg string) {
	fmt.Printf("[%s] %s\n", getTimestamp(), msg)
}

func getTimestamp() string {
	return time.Now().Format("2006/01/02 15:04:05")
}

// printUsage prints usage instructions.
func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}

// ------------------ Client Utility Helpers ------------------

func (s *server) registerClient(name string, conn net.Conn) *client {
	clientColor := s.nextANSIColor()
	client := &client{
		conn:  conn,
		name:  name,
		color: clientColor,
		group: defaultGroup,
	}
	s.joinClientToGroup(client, defaultGroup)
	return client
}

func (s *server) removeClient(client *client, reason error) {
	s.removeClientFromGroup(client.conn, client.group)
	printInfo(fmt.Sprintf("removed client %s from group %s due to: %v", client.name, client.group, reason))
}

func (s *server) totalClients() int {
	groups := s.getGroups()
	count := 0
	for _, group := range groups {
		count += len(group.clients)
	}
	return count
}

func (s *server) sendAndSave(msg message) {
	s.broadcastMessage(msg)
	s.appendHistory(msg)
	appendToLog(msg)
}
