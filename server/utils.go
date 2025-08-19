package server

import (
	"fmt"
	"time"
)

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

func (s *server) registerClient(name string, client *client) *client {
	clientColor := s.nextANSIColor()
	client.name = name
	client.color = clientColor
	client.group = defaultGroup
	s.joinClientToGroup(client, defaultGroup)
	return client
}

func (s *server) removeClient(client *client, reason error) {
	s.removeClientFromGroup(client.conn, client.group)
	err := client.conn.Close()
	if err != nil {
		printInfo(err.Error())
	}

	group := client.group

	leaveMsg := disconnectMessage{
		systemMessage{
			group:     group,
			content:   fmt.Sprintf("[%s] has left the chat.", client.name),
			timestamp: getTimestamp(),
		},
	}
	s.sendAndSave(leaveMsg)

	printInfo(fmt.Sprintf("Removed client %s from group %s due to: %v", client.name, client.group, reason))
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

func (s *server) findClientByName(name string) *client {
	groups := s.getGroups()
	for _, group := range groups {
		for _, client := range group.clients {
			if client.name == name {
				return client
			}
		}
	}
	return nil
}
