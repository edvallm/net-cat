package server

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (s *server) handleClient(client *client) {
	defer client.conn.Close()
	s.send(client, welcomeMessage)
	reader := bufio.NewReader(client.conn)

	client, err := s.setUpNewClient(reader, client)
	if err != nil {
		return
	}

	var lastMsgTimestamp time.Time
	lastMsgTimestamp = time.Now()
	var caughtFlooding uint
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			s.removeClient(client, fmt.Errorf("error reading (disconnected): %v", err))
			return
		}

		if time.Since(lastMsgTimestamp) < messageInterval {
			s.sendln(client, "Flooding is not allowed")
			if caughtFlooding > floodThreshold {
				s.removeClient(client, errors.New("flooding is not allowed"))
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
	s.mu.Lock()
	defer s.mu.Unlock()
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
		s.sendln(client, s.formatOutputMsg(msg))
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

func (s *server) setUpNewClient(reader *bufio.Reader, client *client) (*client, error) {
	for {
		s.send(client, initialNamePrompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			printInfo("Error reading new client name: " + err.Error())
			return nil, err
		}
		name := strings.TrimSpace(input)

		uErr := validateInput(name)
		if uErr.isError {
			s.send(client, uErr.content+" Please choose a name: ")
			continue
		}

		if uErr := s.applyNameChange(client, name); uErr.isError {
			s.send(client, uErr.content+" Please choose a name: ")
			continue
		}
		break
	}
	s.instatiateGroup(defaultGroup)
	client = s.registerClient(client.name, client)
	// Welcome messages
	s.whereAmICommand(client)
	s.sendHistory(client)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.name, defaultGroup))
	joinMsg := connectMessage{
		systemMessage{
			group:     defaultGroup,
			content:   fmt.Sprintf("[%s] has joined the chat.", client.name),
			timestamp: getTimestamp(),
		},
	}
	s.sendAndSave(joinMsg)
	s.sendln(client, ansiBold+"Type /help to see all available commands."+ansiReset)
	return client, nil
}

func (s *server) applyNameChange(client *client, name string) userError {
	uErr := s.validateName(name)
	if uErr.isError {
		return uErr
	}

	s.mu.Lock()
	client.name = name
	s.mu.Unlock()

	return userError{}
}
