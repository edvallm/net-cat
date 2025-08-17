package server

import (
	"net"
	"strings"
	"testing"
	"time"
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
func TestInitializeServer(t *testing.T) {
	tests := []struct {
		name               string
		port               string
		max_clients        int
		color              bool
		want_error         bool
		want_error_message string
	}{
		{
			name:        "Set port",
			port:        "8080",
			max_clients: defaultMaxClients,
			color:       false,
			want_error:  false,
		},
		{
			name:        "Set port and color",
			port:        "8080",
			max_clients: defaultMaxClients,
			color:       true,
			want_error:  false,
		},
		{
			name:        "Set port and other than defaultMaxClients",
			port:        "8080",
			max_clients: 12310001,
			color:       false,
			want_error:  false,
		},
		{
			name:        "Set port and no defaultMaxClients",
			port:        "8080",
			max_clients: 0,
			want_error:  false,
		},
		{
			name:        "No port",
			port:        "",
			max_clients: defaultMaxClients,
			color:       false,
			want_error:  false,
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
			name:        "Invalid max clients",
			port:        "",
			max_clients: -1,
			color:       false,
			want_error:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := serverConfiguration{
				port:       tt.port,
				maxClients: tt.max_clients,
				color:      tt.color,
			}
			s, err := initializeServer(cfg)
			if tt.want_error {
				if err == nil {
					t.Errorf("Expected error: %v, got nil", tt.want_error_message)
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			expectedPort := tt.port
			if expectedPort == "" {
				expectedPort = DefaultPort
			}
			if s.conf.port != expectedPort {
				t.Errorf("Expected port %s, got %s", expectedPort, s.conf.port)
			}
			expectedClients := tt.max_clients
			if expectedClients <= 0 {
				expectedClients = defaultMaxClients
			}
			if s.conf.maxClients != expectedClients {
				t.Errorf("Expected max clients %d, got %d", expectedClients, s.conf.maxClients)
			}
			if s.conf.color != tt.color {
				t.Errorf("Expected color to be %t, got %t", tt.color, s.conf.color)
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
			expected_port:    DefaultPort,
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
			expected_port:    DefaultPort,
			expected_clients: 15,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Wrong max clients given short flag",
			args:             []string{"-m", "--pnv0v3ym1-ymvy--1t0"},
			expected_port:    "8989",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       false,
		},
		{
			name:             "Max clients flags with no value",
			args:             []string{"-m"},
			expected_port:    "8989",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Color flag short flag",
			args:             []string{"-c"},
			expected_port:    DefaultPort,
			expected_clients: defaultMaxClients,
			expected_color:   true,
			want_error:       false,
		},
		{
			name:             "Color flag long flag",
			args:             []string{"--color"},
			expected_port:    DefaultPort,
			expected_clients: defaultMaxClients,
			expected_color:   true,
			want_error:       false,
		},
		{
			name:             "Non existing flag",
			args:             []string{"-t"},
			expected_port:    "8989",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       true,
		},
		{
			name:             "Unexpected argument flag",
			args:             []string{"15154", "unexpected_arg"},
			expected_port:    "8989",
			expected_clients: defaultMaxClients,
			expected_color:   false,
			want_error:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := parseArgs(tt.args)
			if tt.want_error {
				if err == nil {
					t.Errorf("Error was expected, got nil")
				}
				return
			}
			if res.port != tt.expected_port {
				t.Errorf("Expected port %v, got %v", tt.expected_port, res.port)
			}
			if res.maxClients != tt.expected_clients {
				t.Errorf("Expected max clients %v, got %v", tt.expected_clients, res.maxClients)
			}
			if res.color != tt.expected_color {
				t.Errorf("Expected color %v, got %v", tt.expected_color, res.color)
			}
		})
	}
}

func TestStopServer(t *testing.T) {
	cfg, e := parseArgs([]string{"18080"})
	if e != nil {
		t.Errorf("Error: %v", e)
	}
	s, e := initializeServer(cfg)
	if e != nil {
		t.Errorf("Error: %v", e)
	}
	go s.listenAndAccept()
	time.Sleep(100 * time.Millisecond) // Give the server time to start
	conn, err := net.Dial("tcp", "localhost:18080")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	conn.Close()
	err = s.StopServer()
	if err != nil {
		t.Fatalf("Failed to shutdown server: %v", err)
	}
}

func TestHandleClient(t *testing.T) {
	s, err := spawnServerHelper(t, "18079")
	if err != nil {
		t.Fatalf("Failed to start the server: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Give the server time to start

	conn1, err := net.Dial("tcp", "localhost:18079")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn1.Close()

	conn2, err := net.Dial("tcp", "localhost:18079")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn2.Close()

	// Simulate client 1 sending a message
	_, err = conn1.Write([]byte("Alice\n"))
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Wait for the server to process
	_, err = conn2.Write([]byte("Bob\n"))
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Wait for the server to process
	_, err = conn1.Write([]byte("Hello everyone!\n"))
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Wait for the server to process


	// Read the message from client 2
	buffer := make([]byte, 4096)
	_, err = conn2.Read(buffer)
	if err != nil {
		t.Fatalf("Failed to read from server: %v", err)
	}

	trimmed_buffer := strings.ReplaceAll(string(buffer), "\x00", "")
	messages_lines := strings.Split(trimmed_buffer, "\n")

	expectedMessage := "[Alice]: Hello everyone!"
	if messages_lines[len(messages_lines)-2][21:] != expectedMessage {
		t.Errorf("Expected message %#v, got %#v", expectedMessage, messages_lines[len(messages_lines)-2][21:])
	}

	// s.quitch <- struct{}{} // Signal server to shut down
	s.StopServer()
}

// func TestBroadcast(t *testing.T) {
// 	s := server.InitializeServer("8083", defaultMaxClients, false)
// 	go s.ListenAndAccept()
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
// 	s := server.InitializeServer("8084", defaultMaxClients, false)
// 	go s.ListenAndAccept()
// 	time.Sleep(100 * time.Millisecond) // Give the server time to start
//
// 	// Signal server to shut down
// 	//server.quitch <- struct{}{}
// 	time.Sleep(100 * time.Millisecond) // Wait for shutdown
// }
