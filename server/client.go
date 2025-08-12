package server

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

func (s *server) validateName(name string) error {
	if name == "" {
		return errors.New("Empty names are not allowed.")
	}
	if len([]rune(name)) > maxNameLength {
		return errors.New("Names can have up to " + fmt.Sprintf("%d", maxNameLength) + " characters.")
	}
	if s.isNameTaken(name) {
		return errors.New("This name is already taken.")
	}
	return nil
}

func (s *server) handleClient(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(welcomeMessage))
	reader := bufio.NewReader(conn)

	client, err := s.setUpNewClient(reader, conn)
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
			conn.Write([]byte("Flooding is not allowed\n"))
			if caughtFlooding > floodThreshold {
				s.quitCommand(client, "Flooding is not allowed.")
				return
			}
			caughtFlooding++
			continue
		}
		msg = strings.TrimSpace(msg)
		err = validateInput(msg)
		if err != nil {
			conn.Write([]byte(err.Error() + "\n"))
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

func (s *server) isNameTaken(name string) bool {
	// Check if name already exists in any group
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, group := range s.groups {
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
	s.mu.Lock()
	group, ok := s.groups[client.group]
	if !ok {
		s.mu.Unlock()
		return
	}
	// Create a new slice with the same length as the history
	historyCopy := make([]message, len(group.history))
	copy(historyCopy, group.history) // copy the elements
	s.mu.Unlock()
	for _, msg := range historyCopy {
		// Pre-format the broadcast message
		var output string
		if s.conf.color {
			output = msg.getColored()
		} else {
			output = msg.getPlain()
		}
		client.conn.Write([]byte(output))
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
		client.whereAmICommand()
	case msg == "/who":
		s.whoCommand(client)
	case msg == "/help":
		client.helpCommand()
	case msg == "/clear":
		client.clearScreenCommand()
	case msg == "/quit":
		s.quitCommand(client, "client issued /quit command")
	default:
		s.messageCommand(client, msg)
	}
}

func (s *server) setName(reader *bufio.Reader, conn net.Conn) (string, error) {
	var name string
	conn.Write([]byte(initialNamePrompt))
	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			printInfo("error reading name: " + err.Error())
			return "", err
		}
		name = strings.TrimSpace(input)
		err = validateInput(name)
		if err != nil {
			conn.Write([]byte(err.Error() + " Please choose a name: "))
			continue
		}
		err = s.validateName(name)
		if err != nil {
			conn.Write([]byte(err.Error() + " Please choose a name: "))
			continue
		}
		break
	}
	return name, nil
}

func (s *server) instatiateGroup(groupName string) {
	s.mu.Lock()
	if s.groups[groupName] == nil {
		s.groups[groupName] = &group{
			name:    groupName,
			clients: make(map[net.Conn]*client),
			history: []message{},
		}
	}
	s.mu.Unlock()
}

func (s *server) setUpNewClient(reader *bufio.Reader, conn net.Conn) (*client, error) {
	name, err := s.setName(reader, conn)
	if err != nil {
		return nil, err
	}
	s.instatiateGroup(defaultGroup)
	client := s.registerClient(name, conn)
	// Welcome messages
	client.whereAmICommand()
	s.sendHistory(client)
	printInfo(fmt.Sprintf("%s joined group [%s]", client.name, defaultGroup))
	joinMsg := systemMessage{
		group:     defaultGroup,
		content:   fmt.Sprintf("[%s] has joined the chat.", client.name),
		timestamp: getTimestamp(),
	}
	s.broadcastMessage(joinMsg)
	s.mu.Lock()
	s.groups[client.group].history = append(s.groups[client.group].history, joinMsg)
	s.mu.Unlock()
	appendToLog(joinMsg)
	client.conn.Write([]byte(ansiBold + "Type /help to see all available commands.\n" + ansiReset))
	return client, nil
}
