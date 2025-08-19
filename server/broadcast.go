package server

import (
	"fmt"
)

/*
 * Error struct for informing the clients about errors, rules or warnings as
 * replies to their inputs.
 */
type userError struct {
	content string
	isError bool
}

/*
 * Message structures
 *
 * The following 3 structures have as receipient a whole group
 * broadcastMessage() is responsible for sending these to each on of the clients
 *
 * They are separated in 3 categories and their names should be easy to see
 * to which events are being used.
 *
 */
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

type connectMessage struct {
	systemMessage
}

type disconnectMessage struct {
	systemMessage
}

type joinMessage struct {
	systemMessage
}

type leaveMessage struct {
	systemMessage
}

/*
 * The following interace is required to be implemented for each of the above
 * structures, solely for convenience.
 *
 */
type message interface {
	getGroupName() string
	getPlain() string
	getColored() string
}

// Message interface implementations for nameChangeMessage
func (m nameChangeMessage) getGroupName() string {
	return m.group
}

func (m nameChangeMessage) getPlain() string {
	return fmt.Sprintf("[%s] [%s] changed their name to [%s]", m.timestamp, m.oldName, m.newName)
}

func (m nameChangeMessage) getColored() string {
	return colorCyan + m.getPlain() + ansiReset
}

// Message interface implementation for systemMessage
func (m systemMessage) getGroupName() string {
	return m.group
}

func (m systemMessage) getPlain() string {
	return "[" + m.timestamp + "] " + m.content
}

func (m systemMessage) getColored() string {
	return colorYellow + m.getPlain() + ansiReset
}

func (m connectMessage) getColored() string {
	return colorGreen + m.getPlain() + ansiReset
}

func (m disconnectMessage) getColored() string {
	return colorRed + m.getPlain() + ansiReset
}

func (m joinMessage) getColored() string {
	return colorBlue + m.getPlain() + ansiReset
}

func (m leaveMessage) getColored() string {
	return colorMagenta + m.getPlain() + ansiReset
}

// Message interface implementation for userMessage
func (m userMessage) getGroupName() string {
	return m.group
}

func (m userMessage) getPlain() string {
	return "[" + m.timestamp + "][" + m.clientName + "]: " + m.content
}

func (m userMessage) getColored() string {
	return "[" + m.timestamp + "][" + m.clientColor + m.clientName + ansiReset + "]: " + m.content
}

// Selects colored or monochromatic output and returns it
func (s *server) formatOutputMsg(msg message) string {
	if s.conf.color {
		return msg.getColored()
	}
	return msg.getPlain()
}

/*
 * Sends a message to a client
 * Avoid using this, instead use the wrapper functions after this one
 */
func (s *server) sendMessage(client *client, msg string) {
	if _, err := client.conn.Write([]byte(msg)); err != nil {
		printInfo(err.Error())
		s.removeClient(client, err)
	}
}

// Wrapper of sendMessage command
func (s *server) send(client *client, msg string) {
	s.sendMessage(client, msg)
}

// Wrapper of sendMessage command, prints new line at the end of the string
func (s *server) sendln(client *client, msg string) {
	s.sendMessage(client, msg+"\n")
}

// Broadcasts messages to a whole group
func (s *server) broadcastMessage(msg message) {
	group := s.getGroup(msg.getGroupName())
	if group.isEmpty() {
		return
	}
	output := s.formatOutputMsg(msg)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, client := range group.clients {
		s.sendln(client, output)
	}
}
