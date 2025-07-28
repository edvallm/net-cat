package server

func broadcastToGroup(message, group string) {
	for _, client := range groups[group] {
		client.Conn.Write([]byte(message))
	}
}
