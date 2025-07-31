package server

import (
	// "net"
	"testing"
	// "time"
)

// const defaultMaxClients = 10

// Look also @
// https://dev.to/williamhgough/how-to-test-tcpudp-connections-in-go---part-1-3bga
//
//	chatServer := &Server{
//	    Groups:       make(map[string]map[net.Conn]*Client),
//	    ClientGroups: make(map[net.Conn]string),
//	    GroupHistory: make(map[string][]string),
//	    Port:         port,
//	    MaxClients:   maxClients,
//	    UserColors:   make(map[string]string),
//	    Color:        useColor,
//	}
func TestNewServer(t *testing.T) {
	tests := []struct {
		name               string
		port               string
		max_clients        int
		color              bool
		want_error         bool
		want_error_message string
	}{
		{
			name:               "Set port",
			port:               "8080",
			max_clients:        defaultMaxClients,
			color:              false,
			want_error:         false,
			want_error_message: "",
		},
		{
			name:               "Set port and color",
			port:               "8080",
			max_clients:        defaultMaxClients,
			color:              true,
			want_error:         false,
			want_error_message: "",
		},
		{
			name:               "Set port and other than defaultMaxClients",
			port:               "8080",
			max_clients:        12310001,
			color:              false,
			want_error:         false,
			want_error_message: "",
		},
		{
			name:               "Set port and no defaultMaxClients",
			port:               "8080",
			want_error:         false,
			want_error_message: "",
		},
		{
			name:               "No port",
			port:               "",
			max_clients:        defaultMaxClients,
			color:              false,
			want_error:         false,
			want_error_message: "",
		},
		{
			name:               "Invalid port",
			port:               "9999asdfas9fa",
			max_clients:        defaultMaxClients,
			color:              false,
			want_error:         true,
			want_error_message: "Error: Invalid port number",
		},
		{
			name:               "Invalid max clients",
			port:               "",
			max_clients:        -1,
			color:              false,
			want_error:         false,
			want_error_message: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := ServerConfiguration{
				port:       tt.port,
				maxClients: tt.max_clients,
				color:      tt.color,
			}
			s, err := NewServer(cfg)
			if !tt.want_error {
				if err != nil {
					t.Fatalf("%v\n", err.Error())
				}
				if s.Port != tt.port {
					if tt.port == "" && s.Port != "8989" {
						t.Errorf("Expected port %s, got %s", tt.port, s.Port)
					}
				}
				if s.MaxClients != tt.max_clients || tt.max_clients == 0 {
					if tt.max_clients == 0 && s.MaxClients != 10 {
						t.Errorf("Expected max clients %d, got %d", tt.max_clients, s.MaxClients)
					}
				}
				if s.Color != tt.color {
					t.Errorf("Expected color to be %t, got %t", tt.color, s.Color)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error: %v, got %v\n", tt.want_error_message, err)
				}
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		expected_port      string
		expected_clients   int
		expected_color     bool
		want_error         bool
		want_error_message string
	}{
		{
			name:             "No args",
			args:             []string{},
			expected_port:    defaultPort,
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Port given",
			args:             []string{"1523"},
			expected_port:    "1523",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Wrong port given",
			args:             []string{"621541"},
			expected_port:    "",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Max clients given short flag",
			args:             []string{"-m", "15"},
			expected_port:    "8989",
			expected_clients: 15,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Max clients given long flag",
			args:             []string{"--maxclients", "15"},
			expected_port:    defaultPort,
			expected_clients: 15,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Wrong max clients given short flag",
			args:             []string{"-m", "--pnv0v3ym1-ymvy--1t0"},
			expected_port:    "8989",
			expected_clients: 15,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Max clients flags with no value",
			args:             []string{"-m"},
			expected_port:    "8989",
			expected_clients: 15,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Color flag short flag",
			args:             []string{"-c"},
			expected_port:    defaultPort,
			expected_clients: defaultMaxClients,
			expected_color:   true,
			want_error:       false,
		},
		{
			name:             "Color flag long flag",
			args:             []string{"--color"},
			expected_port:    defaultPort,
			expected_clients: defaultMaxClients,
			expected_color:   true,
			want_error:       false,
		},
		{
			name:             "Non existing flag",
			args:             []string{"-t"},
			expected_port:    "8989",
			expected_clients: 15,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Unexpected argument flag",
			args:             []string{"15154", "unexpected_arg"},
			expected_port:    "8989",
			expected_clients: 15,
			expected_color:   false,
			want_error:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := ParseArgs(tt.args)
			if tt.want_error {
				if err == nil {
					t.Errorf("Error was expected, got %v", err)
				}
			} else {
				if res.port != tt.expected_port {
					t.Errorf("Expected port %v, got %v", tt.expected_port, res.port)
				}
				if res.maxClients != tt.expected_clients {
					t.Errorf("Expected max clients %v, got %v", tt.expected_clients, res.maxClients)
				}
				if res.color != tt.expected_color {
					t.Errorf("Expected color %v, got %v", tt.expected_color, res.color)
				}
			}
		})
	}
}

//
// func TestServerStart(t *testing.T) {
// 	s := server.NewServer("8081", defaultMaxClients, false)
// 	go func() {
// 		err := s.Run()
// 		if err != nil {
// 			t.Errorf("Server failed to start: %v", err)
// 		}
// 	}()
// 	time.Sleep(100 * time.Millisecond) // Give the server time to start
//
// 	conn, err := net.Dial("tcp", "localhost:8081")
// 	if err != nil {
// 		t.Fatalf("Failed to connect to server: %v", err)
// 	}
// 	conn.Close()
// 	//server.quitch <- struct{}{} // Signal server to shut down
// }
//
// func TestHandleClient(t *testing.T) {
// 	s := server.NewServer("8082", defaultMaxClients, false)
// 	go s.Run()
// 	time.Sleep(100 * time.Millisecond) // Give the server time to start
//
// 	conn1, err := net.Dial("tcp", "localhost:8082")
// 	if err != nil {
// 		t.Fatalf("Failed to connect to server: %v", err)
// 	}
// 	defer conn1.Close()
//
// 	conn2, err := net.Dial("tcp", "localhost:8082")
// 	if err != nil {
// 		t.Fatalf("Failed to connect to server: %v", err)
// 	}
// 	defer conn2.Close()
//
// 	// Simulate client 1 sending a message
// 	go func() {
// 		conn1.Write([]byte("Alice\n"))
// 		time.Sleep(100 * time.Millisecond) // Wait for the server to process
// 		conn1.Write([]byte("Hello everyone!\n"))
// 	}()
//
// 	// Read the message from client 2
// 	buffer := make([]byte, 1024)
// 	n, err := conn2.Read(buffer)
// 	if err != nil {
// 		t.Fatalf("Failed to read from server: %v", err)
// 	}
//
// 	expectedMessage := "[Alice][Hello everyone!]: Hello everyone!\n"
// 	if string(buffer[:n]) != expectedMessage {
// 		t.Errorf("Expected message %s, got %s", expectedMessage, string(buffer[:n]))
// 	}
//
// 	//server.quitch <- struct{}{} // Signal server to shut down
// }
//
// func TestBroadcast(t *testing.T) {
// 	s := server.NewServer("8083", defaultMaxClients, false)
// 	go s.Run()
// 	time.Sleep(100 * time.Millisecond) // Give the server time to start
//
// 	conn1, err := net.Dial("tcp", "localhost:8083")
// 	if err != nil {
// 		t.Fatalf("Failed to connect to server: %v", err)
// 	}
// 	defer conn1.Close()
//
// 	conn2, err := net.Dial("tcp", "localhost:8083")
// 	if err != nil {
// 		t.Fatalf("Failed to connect to server: %v", err)
// 	}
// 	defer conn2.Close()
//
// 	// Simulate client 1 sending a message
// 	go func() {
// 		conn1.Write([]byte("Bob\n"))
// 		time.Sleep(100 * time.Millisecond) // Wait for the server to process
// 		conn1.Write([]byte("Hi there!\n"))
// 	}()
//
// 	// Read the message from client 2
// 	buffer := make([]byte, 1024)
// 	n, err := conn2.Read(buffer)
// 	if err != nil {
// 		t.Fatalf("Failed to read from server: %v", err)
// 	}
//
// 	expectedMessage := "[Bob][Hi there!]: Hi there!\n"
// 	if string(buffer[:n]) != expectedMessage {
// 		t.Errorf("Expected message %s, got %s", expectedMessage, string(buffer[:n]))
// 	}
//
// 	//server.quitch <- struct{}{} // Signal server to shut down
// }
//
// func TestServerShutdown(t *testing.T) {
// 	s := server.NewServer("8084", defaultMaxClients, false)
// 	go s.Run()
// 	time.Sleep(100 * time.Millisecond) // Give the server time to start
//
// 	// Signal server to shut down
// 	//server.quitch <- struct{}{}
// 	time.Sleep(100 * time.Millisecond) // Wait for shutdown
// }
