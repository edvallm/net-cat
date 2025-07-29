package server

import "strings"

func (s *Server) broadcastToGroup(fullMsg, group, msgType string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	for _, client := range s.Groups[group] {
		var output string
		if s.Color {
			switch msgType {
			case "system":
				// system messages entirely in cyan
				output = ColorCyan + fullMsg + ColorReset
			case "namechange":
				// name change in magenta
				output = ColorMagenta + fullMsg + ColorReset
			case "user":
				// color only the prefix [YYYY-MM-DD HH:MM:SS][name]: using sender's color
				idx := strings.Index(fullMsg, "]: ")
				if idx >= 0 {
					idx += 3 // include "]: "
					prefix := fullMsg[:idx]
					rest := fullMsg[idx:]
					// extract sender name
					sender := extractNameFromMessage(fullMsg)
					senderColor := findClientColor(s.Groups[group], sender)
					if senderColor == "" {
						senderColor = ColorYellow // fallback
					}
					output = senderColor + prefix + ColorReset + rest
				} else {
					// fallback: color entire line using yellow
					output = ColorYellow + fullMsg + ColorReset
				}
			default:
				output = fullMsg
			}
		} else {
			output = fullMsg
		}

		client.Conn.Write([]byte(output))
	}
}
