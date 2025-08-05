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
	s.Mu.Lock()
	group := s.Groups[msg.Group]
	s.Mu.Unlock()

	if group == nil {
		return
	}

	// Pre-format the broadcast message
	var output string
	if s.conf.color {
		output = colorizeMessage(msg)
	} else {
		output = msg.Content
	}
	for _, client := range group.Clients {
		// Send synchronously to each client, removing any that error
		if _, err := client.Conn.Write([]byte(output)); err != nil {
			s.removeClient(client, err)
		}
	}
}

// formatBroadcastContent returns the final string with or without color depending on type and flags.
func colorizeMessage(msg BroadcastMessage) string {
	switch msg.Type {
	case BroadcastSystem:
		return ColorCyan + msg.Content + AnsiReset
	case BroadcastNameChange:
		return ColorMagenta + msg.Content + AnsiReset
	case BroadcastUser:
		color := msg.SenderColor
		if color == "" {
			color = ColorYellow
		}
		if idx := strings.Index(msg.Content, "]: "); idx >= 0 {
			idx += 2
			prefix := msg.Content[:idx]
			rest := msg.Content[idx:]
			return color + prefix + AnsiReset + rest
		}
	}
	return msg.Content
}
