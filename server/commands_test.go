package server

import (
	"net"
	"testing"
	"time"
)

// Spawns a server and returns it. We require a port for not messing with other
// server instances that might spawn concurrently with the one we are testing
// at any momemnt.
func spawnServerHelper(t *testing.T, port string) (*server, error) {
	// 	go StartServer([]string{})
	cfg, e := parseArgs([]string{port})
	if e != nil {
		t.Errorf("Error: %v", e)
		return nil, e
	}
	s, e := initializeServer(cfg)
	if e != nil {
		t.Errorf("Error: %v", e)
		return nil, e
	}
	go s.listenAndAccept()
	return s, nil
}

// Tests changeNameCommand
func TestChangeNameCommand(t *testing.T) {
	tests := []struct {
		name    string
		// payload is a series of inputs we want our client to send
		payload [][]byte
		want    *client
	}{
		{
			name:    "Valid name",
			payload: [][]byte{
				[]byte("name_tester\n"),
				[]byte("/name name_tester2\n"),
			},
			want: &client{ name: "name_tester2", group: "general" },
		},
		{
			name:    "Empty name",
			payload: [][]byte{
				[]byte("name_tester\n"),
				[]byte("/name  \n"),
			},
			want: &client{ name: "name_tester", group: "general" },
		},
		{
			name:    "Invalid chars",
			payload: [][]byte{
				[]byte("name_tester\n"),
				[]byte("/name name_tester\x00\n"),
			},
			want: &client{ name: "name_tester", group: "general" },
		},
		{
			name:    "Invalid length",
			payload: [][]byte{
				[]byte("name_tester\n"),
				[]byte("/name name_tester_okookokok\n"),
			},
			want: &client{ name: "name_tester", group: "general" },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We spawn our server. Port should be different than other tests'
			// ports. Could be improved like automating this
			s, err := spawnServerHelper(t, "18081")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			time.Sleep(100 * time.Millisecond)
			// Client connection
			conn, err := net.Dial("tcp", "localhost:18081")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			// We send each payload with 100ms delay to avoid
			// triggering the flood-prevention part
			for _, b := range tt.payload {
				_, err = conn.Write(b)
				if err != nil {
					t.Errorf("Error: %v", err)
				}
				time.Sleep(100 * time.Millisecond)
			}
			// We make a buffer for reading server's replies. Just in case we
			// might need to.
			buffer := make([]byte, 1024)
			n, err := conn.Read(buffer)
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			if n == 0 {
				t.Errorf("Error: Empty reply")
			}
			// We set up for our target group
			target_group := s.groups["general"]
			// Find our user, it should be only one at this point
			var got *client
			for _, l := range target_group.clients {
				got = l
			}
			// Do comapre (aka test)
			if got.name != tt.want.name {
				t.Errorf("Expected %v, got %v\n", tt.want.name, got.name)
			}
			// Disconnect and close server
			conn.Write([]byte("/quit\n"))
			s.StopServer()
		})
	}
}

// Test joinGroupCommand
func TestJoinGroupCommand(t *testing.T) {
	tests := []struct {
		name    string
		payload [][]byte
		want    *client
	}{
		{
			name:    "Valid name",
			payload: [][]byte{
				[]byte("join_tester\n"),
				[]byte("/join a group\n"),
			},
			want: &client{ name: "join_tester", group: "a group" },
		},
		{
			name:    "Empty name",
			payload: [][]byte{
				[]byte("join_tester\n"),
				[]byte("/join  \n"),
			},
			want: &client{ name: "join_tester", group: "general" },
		},
		{
			name:    "Invalid chars",
			payload: [][]byte{
				[]byte("join_tester\n"),
				[]byte("/join name_tester\x00\n"),
			},
			want: &client{ name: "join_tester", group: "general" },
		},
		{
			name:    "Invalid length",
			payload: [][]byte{
				[]byte("join_tester\n"),
				[]byte("/join join_tester_okookokokasdfas\n"),
			},
			want: &client{ name: "join_tester", group: "general" },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := spawnServerHelper(t, "18082")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			time.Sleep(100 * time.Millisecond)
			conn, err := net.Dial("tcp", "localhost:18082")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			// We send each payload with 100ms delay to avoid
			// triggering the flood-prevention part
			for _, b := range tt.payload {
				_, err = conn.Write(b)
				if err != nil {
					t.Errorf("Error: %v", err)
				}
				time.Sleep(100 * time.Millisecond)
			}
			buffer := make([]byte, 1024)
			n, err := conn.Read(buffer)
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			if n == 0 {
				t.Errorf("Error: Empty reply")
			}
			target_group, ok := s.groups[tt.want.group]
			if !ok {
				t.Fatalf("Couldn't select the target_group")
			}
			// Find our user, it should be only one
			var got *client
			for _, l := range target_group.clients {
				got = l
			}
			// Do comapre (aka test)
			if got.group != tt.want.group {
				t.Errorf("Expected %v, got %v\n", tt.want.name, got.name)
			}
			// Disconnect and close server
			conn.Write([]byte("/quit\n"))
			s.StopServer()
		})
	}
}

// Test joinGroupCommand
func TestWhereAmICommand(t *testing.T) {
	tests := []struct {
		name    string
		payload [][]byte
		want    string
	}{
		{
			name:    "Just joined (general)",
			payload: [][]byte{
				[]byte("wai_test\n"),
				// []byte("/join a group\n"),
			},
			want: "general",
		},
		{
			name:    "Joined a different group",
			payload: [][]byte{
				[]byte("wai_test\n"),
				[]byte("/join group2\n"),
			},
			want: "group2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := spawnServerHelper(t, "18083")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			time.Sleep(100 * time.Millisecond)
			conn, err := net.Dial("tcp", "localhost:18083")
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			// We send each payload with 100ms delay to avoid
			// triggering the flood-prevention part
			for _, b := range tt.payload {
				_, err = conn.Write(b)
				if err != nil {
					t.Errorf("Error: %v", err)
				}
				time.Sleep(100 * time.Millisecond)
			}
			buffer := make([]byte, 1024)
			n, err := conn.Read(buffer)
			if err != nil {
				t.Errorf("Error: %v", err)
			}
			if n == 0 {
				t.Errorf("Error: Empty reply")
			}
			// Find our user, it should be only one
			target_client := s.findClientByName("wai_test")
			if target_client == nil {
				t.Fatalf("Expected user was not found\n")
			}
			got := target_client.group
			// Do comapre (aka test)
			if got != tt.want {
				t.Errorf("Expected %v, got %v\n", tt.want, got)
			}
			// Disconnect and close server
			conn.Write([]byte("/quit\n"))
			s.StopServer()
			time.Sleep(100 * time.Millisecond)
		})
	}
}
