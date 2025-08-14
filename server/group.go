package server

import "net"

func (s *server) instatiateGroup(groupName string) {
	s.mu.Lock()
	if s.groups[groupName] == nil {
		s.groups[groupName] = &group{
			name:    groupName,
			clients: make(map[net.Conn]*client),
			history: []message{},
		}
	}
	s.mu.Unlock()
}

func (g *group) isEmpty() bool {
	emptyGroup := group{}
	return g == &emptyGroup
}

func (s *server) getGroups() []group {
	s.mu.Lock()
	defer s.mu.Unlock()
	groups := make([]group, 0, len(s.groups))
	for _, group := range s.groups {
		groups = append(groups, *group)
	}
	return groups
}

func (s *server) getGroup(groupName string) group {
	s.mu.Lock()
	defer s.mu.Unlock()
	selectedGroup, exists := s.groups[groupName]
	if !exists {
		return group{}
	}
	return *selectedGroup
}

func (s *server) removeClientFromGroup(conn net.Conn, groupName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.groups[groupName]
	if !ok {
		return
	}
	delete(s.groups[groupName].clients, conn)
}

func (s *server) joinClientToGroup(client *client, groupName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[groupName].clients[client.conn] = client
	client.group = groupName
}

func (c *client) getGroup() string {
	return c.group
}

func (s *server) getHistory(client *client) []message {
	group := s.getGroup(client.group)
	if group.isEmpty() {
		return nil
	}
	history := make([]message, len(group.history))
	copy(history, group.history) // copy the elements
	return history
}
