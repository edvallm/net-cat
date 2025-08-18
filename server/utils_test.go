package server

import (
	"net"
	"testing"
	"time"
)

func TestTotalClients(t *testing.T) {
	type clients []struct {
		name string
	}
	tests := []struct {
		name             string
		clients          clients
		expected_clients int
	}{
		{
			name:             "No one online",
			expected_clients: 0,
		},
		{
			name:             "One client online",
			expected_clients: 1,
			clients: clients{
				{name: "Alice"},
			},
		},
		{
			name:             "Two clients online",
			expected_clients: 2,
			clients: clients{
				{name: "Alice"},
				{name: "Bob"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, e := spawnServerHelper(t, "18084")
			if e != nil {
				t.Fatalf("Error: %s", e.Error())
			}
			time.Sleep(100 * time.Millisecond)
			var clients []net.Conn
			if tt.expected_clients > 0 {
				for _, client := range tt.clients {
					c, e := net.Dial("tcp", "localhost:18084")
					if e != nil {
						t.Fatalf("Error: %s", e.Error())
					}
					c.Write([]byte(client.name + "\n"))
					clients = append(clients, c)
					t.Logf("More info: %v", s)
					time.Sleep(100 * time.Millisecond)
				}
			}
			time.Sleep(100 * time.Millisecond)
			got := s.totalClients()
			if got != tt.expected_clients {
				t.Errorf("Error: expected %d got %d", tt.expected_clients, got)
				t.Errorf("More info: %v", s)
			}
			for _, client := range clients {
				client.Write([]byte("/quit\n"))
			}
			e = s.StopServer()
			if e != nil {
				t.Fatalf("Error: %s", e.Error())
			}
		})
	}
}
