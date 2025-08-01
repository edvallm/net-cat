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
	s.Mu.Lock()
	group := s.Groups[msg.Group]
	s.Mu.Unlock()

	if group == nil {
		return
	}

	for _, client := range group.Clients {
		output := formatBroadcastContent(msg, s.Color)

		// Use closure to capture client and message safely
		safeGo(func(c *Client, out string) func() {
			return func() {
				if _, err := c.Conn.Write([]byte(out)); err != nil {
					s.removeClient(c, err)
				}
			}
		}(client, output))
	}
}

// formatBroadcastContent returns the final string with or without color depending on type and flags.
func formatBroadcastContent(msg BroadcastMessage, colorEnabled bool) string {
	switch msg.Type {
	case BroadcastSystem:
		if colorEnabled {
			return ColorCyan + msg.Content + ColorReset
		}
	case BroadcastNameChange:
		if colorEnabled {
			return ColorMagenta + msg.Content + ColorReset
		}
	case BroadcastUser:
		color := msg.SenderColor
		if color == "" {
			color = ColorYellow
		}
		if idx := strings.Index(msg.Content, "]: "); idx >= 0 {
			idx += 3
			prefix := msg.Content[:idx]
			rest := msg.Content[idx:]
			if colorEnabled {
				return color + prefix + ColorReset + rest
			}
			return prefix + rest
		}
		if colorEnabled {
			return color + msg.Content + ColorReset
		}
	}
	return msg.Content
}
