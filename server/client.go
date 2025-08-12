package server

import (
	"bufio"
	"fmt"
	"strings"
	"time"
)

func (s *server) handleClient(client *client) {
	defer client.conn.Close()
	client.conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(client.conn)

	client, err := s.setUpNewClient(reader, client)
	if err != nil {
		s.quitCommand(client, "error setting up client")
		return
	}

	var lastMsgTimestamp time.Time
	lastMsgTimestamp = time.Now()
	var caughtFlooding uint
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			s.quitCommand(client, "client disconnected")
			return
		}

		if time.Since(lastMsgTimestamp) < messageInterval {
			client.conn.Write([]byte("Flooding is not allowed\n"))
			if caughtFlooding > floodThreshold {
				s.quitCommand(client, "Flooding is not allowed.")
				return
			}
			caughtFlooding++
			continue
		}

		msg = strings.TrimSpace(msg)
		uErr := validateInput(msg)
		if uErr.isError {
			s.sendln(client, uErr.content)
			continue
		}
		if msg == "" {
			continue
		}
		s.parseMessageOrCommand(client, msg)
		if msg == "/quit" {
			return
		}
		lastMsgTimestamp = time.Now()
		caughtFlooding = 0
	}
}

// Check if name already exists in any group
func (s *server) isNameTaken(name string) bool {
	groups := s.getGroups()
	for _, group := range groups {
		for _, existingClient := range group.clients {
			if existingClient.name == name {
				return true
			}
		}
	}
	return false
}

// Send chat history for the group, preserving each user's color on the prefix
func (s *server) sendHistory(client *client) {
	history := s.getHistory(client)
	if history == nil {
		return
	}
	for _, msg := range history {
		client.conn.Write([]byte(s.formatOutputMsg(msg)))
	}
}

func (s *server) parseMessageOrCommand(client *client, msg string) {
	msg = strings.TrimSpace(msg)

	switch {
	case strings.HasPrefix(msg, "/name "):
		newNickname := strings.TrimPrefix(msg, "/name ")
		s.changeNameCommand(client, newNickname)

	case strings.HasPrefix(msg, "/join "):
		groupToJoin := strings.TrimPrefix(msg, "/join ")
		s.joinGroupCommand(client, groupToJoin)

	case msg == "/groups":
		s.groupListCommand(client)
	case msg == "/whereami":
		s.whereAmICommand(client)
	case msg == "/who":
		s.whoCommand(client)
	case msg == "/help":
		s.helpCommand(client)
	case msg == "/clear":
		s.clearScreenCommand(client)
	case msg == "/quit":
		s.quitCommand(client, "client issued /quit command")
	default:
		s.messageCommand(client, msg)
	}
}

func (s *server) setName(reader *bufio.Reader, client *client) (string, error) {
	var name string
	client.conn.Write([]byte(initialNamePrompt))
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			printInfo("error reading name: " + err.Error())
			return "", err
		}
		name = strings.TrimSpace(input)
		uErr := validateInput(name)
		if uErr.isError {
			s.send(client, uErr.content)
			client.conn.Write([]byte(" Please choose a name: "))
			continue
		}
		uErr = s.validateName(name)
		if uErr.isError {
			s.send(client, uErr.content)
			client.conn.Write([]byte(" Please choose a name: "))
			continue
		}
		break
	}
	return name, nil
}

func (s *server) setUpNewClient(reader *bufio.Reader, client *client) (*client, error) {
	name, err := s.setName(reader, client)
	if err != nil {
		return nil, err
	}
	s.instatiateGroup(defaultGroup)
	client = s.registerClient(name, client)
	// Welcome messages
	s.whereAmICommand(client)
	s.sendHistory(client)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.name, defaultGroup))
	joinMsg := systemMessage{
		group:     defaultGroup,
		content:   fmt.Sprintf("[%s] has joined the chat.", client.name),
		timestamp: getTimestamp(),
	}
	s.sendAndSave(joinMsg)
	client.conn.Write([]byte(ansiBold + "Type /help to see all available commands.\n" + ansiReset))
	return client, nil
}
