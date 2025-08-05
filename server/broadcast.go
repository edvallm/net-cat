package server

import (
	"strings"
)

// Constants for message types
const (
	BroadcastSystem     = "system"
	BroadcastUser       = "user"
	BroadcastNameChange = "namechange"
)

// BroadcastToGroup sends a message to all clients in a group with optional coloring.
func (s *Server) BroadcastToGroup(msg BroadcastMessage) {
	s.mu.Lock()
	group := s.groups[msg.group]
	s.mu.Unlock()

	if group == nil {
		return
	}

	// Pre-format the broadcast message
	var output string
	if s.conf.color {
		output = colorizeMessage(msg)
	} else {
		output = msg.content
	}
	for _, client := range group.clients {
		// Send synchronously to each client, removing any that error
		if _, err := client.conn.Write([]byte(output)); err != nil {
			s.removeClient(client, err)
		}
	}
}

// formatBroadcastContent returns the final string with or without color depending on type and flags.
func colorizeMessage(msg BroadcastMessage) string {
	switch msg.messageType {
	case BroadcastSystem:
		return colorCyan + msg.content + colorReset
	case BroadcastNameChange:
		return colorMagenta + msg.content + colorReset
	case BroadcastUser:
		color := msg.SenderColor
		if color == "" {
			return msg.content
		}
		if idx := strings.Index(msg.content, "]: "); idx >= 0 {
			idx += 2
			prefix := msg.content[:idx]
			rest := msg.content[idx:]
			return color + prefix + colorReset + rest
		}
	}
	return msg.content
}
