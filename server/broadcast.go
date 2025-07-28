package server

func (s *Server) broadcastToGroup(message, group string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	for _, client := range s.Groups[group] {
		client.Conn.Write([]byte(message))
	}
}
