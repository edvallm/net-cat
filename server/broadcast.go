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

// BroadcastMessage represents a message sent to all users in a group.
type BroadcastMessage struct {
	Group       string
	Content     string
	Type        string // system | user | namechange
	SenderColor string // used for "user" messages
}

// BroadcastToGroup sends a message to all clients in a group with optional coloring.
func (s *Server) BroadcastToGroup(msg BroadcastMessage) {
	// Lookup group under lock
	s.Mu.Lock()
	groupEntry, ok := s.Groups[msg.Group]
	s.Mu.Unlock()

	// If group doesn't exist or has no clients, nothing to do
	if !ok || len(groupEntry.Clients) == 0 {
		return
	}

	// Copy clients slice so we can unlock before I/O
	clients := make([]*Client, 0, len(groupEntry.Clients))
	for _, c := range groupEntry.Clients {
		clients = append(clients, c)
	}

	// Pre-format the broadcast message
	output := formatBroadcastContent(msg, s.Color)

	// Send synchronously to each client, removing any that error
	for _, client := range clients {
		if _, err := client.Conn.Write([]byte(output)); err != nil {
			s.removeClient(client, err)
		}
	}
}

// formatBroadcastContent returns the final string with or without color
// depending on message type and server's color setting.
func formatBroadcastContent(msg BroadcastMessage, colorEnabled bool) string {
	switch msg.Type {
	case BroadcastSystem:
		if colorEnabled {
			return ColorCyan + msg.Content + ColorReset
		}
		return msg.Content

	case BroadcastNameChange:
		if colorEnabled {
			return ColorMagenta + msg.Content + ColorReset
		}
		return msg.Content

	case BroadcastUser:
		c := msg.SenderColor
		if c == "" {
			c = ColorYellow
		}
		if idx := strings.Index(msg.Content, "]: "); idx >= 0 {
			// Split "[timestamp][name]: " from the rest
			idx += 3
			prefix := msg.Content[:idx]
			rest := msg.Content[idx:]
			if colorEnabled {
				return c + prefix + ColorReset + rest
			}
			return prefix + rest
		}
		// Fallback: color entire content
		if colorEnabled {
			return c + msg.Content + ColorReset
		}
		return msg.Content
	}

	// Default: no coloring
	return msg.Content
}
