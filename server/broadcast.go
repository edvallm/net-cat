package server

import (
	"fmt"
	"strings"
)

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
					senderColor := findClientColor(sender, s)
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

		if _, err := client.Conn.Write([]byte(output)); err != nil {
			// write failed: client probably disconnected
			s.Mu.Lock()
			grp := s.ClientGroups[client.Conn]
			delete(s.Groups[grp], client.Conn)
			delete(s.ClientGroups, client.Conn)
			s.ClientCount--
			s.Mu.Unlock()
			printWarning(fmt.Sprintf("removed client %s due to write error: %v", client.Name, err))
		}

	}
}
