package server

import (
	"fmt"
)

type systemMessage struct {
	group     string
	content   string
	timestamp string
}

type userMessage struct {
	group       string
	content     string
	timestamp   string
	clientName  string
	clientColor string
}

type nameChangeMessage struct {
	group     string
	timestamp string
	oldName   string
	newName   string
}

type message interface {
	getGroup() string
	getPlain() string
	getColored() string
}

// message interface implementation for nameChangeMessage
func (m nameChangeMessage) getGroup() string {
	return m.group
}

func (m nameChangeMessage) getPlain() string {
	return fmt.Sprintf("[%s] %s changed their name to %s\n", m.timestamp, m.oldName, m.newName)
}

func (m nameChangeMessage) getColored() string {
	return colorMagenta + m.getPlain() + ansiReset
}

// message interface implementation for systemMessage
func (m systemMessage) getGroup() string {
	return m.group
}

func (m systemMessage) getPlain() string {
	return "[" + m.timestamp + "] " + m.content + "\n"
}

func (m systemMessage) getColored() string {
	return ColorLightOrange + m.getPlain() + ansiReset
}

// message interface implementation for userMessage
func (m userMessage) getGroup() string {
	return m.group
}

func (m userMessage) getPlain() string {
	return "[" + m.timestamp + "][" + m.clientName + "]: " + m.content + "\n"
}

func (m userMessage) getColored() string {
	return "[" + m.timestamp + "][" + m.clientColor + m.clientName + ansiReset + "]: " + m.content + "\n"
}

func (s *server) broadcastMessage(msg message) {
	s.mu.Lock()
	group := s.groups[msg.getGroup()]
	s.mu.Unlock()
	if group == nil {
		return
	}
	// Pre-format the broadcast message
	var output string
	if s.conf.color {
		output = msg.getColored()
	} else {
		output = msg.getPlain()
	}
	for _, client := range group.clients {
		// Send synchronously to each client, removing any that error
		if _, err := client.conn.Write([]byte(output)); err != nil {
			s.removeClient(client, err)
		}
	}
}
