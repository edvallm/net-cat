package main

import (
	"net"
	"net-cat/server"
	"testing"
	"time"
)

const defaultMaxClients = 10

// Look also @
// https://dev.to/williamhgough/how-to-test-tcpudp-connections-in-go---part-1-3bga
func TestNewServer(t *testing.T) {
	s := server.NewServer("8080", defaultMaxClients, false)
	if s.Port != "8080" {
		t.Errorf("Expected port 8080, got %s", s.Port)
	}
	if s.MaxClients != defaultMaxClients {
		t.Errorf("Expected max clients %d, got %d", defaultMaxClients, s.MaxClients)
	}
}

func TestServerStart(t *testing.T) {
	s := server.NewServer("8081", defaultMaxClients, false)
	go func() {
		err := s.Run()
		if err != nil {
			t.Errorf("Server failed to start: %v", err)
		}
	}()
	time.Sleep(100 * time.Millisecond) // Give the server time to start

	conn, err := net.Dial("tcp", "localhost:8081")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	conn.Close()
	//server.quitch <- struct{}{} // Signal server to shut down
}

func TestHandleClient(t *testing.T) {
	s := server.NewServer("8082", defaultMaxClients, false)
	go s.Run()
	time.Sleep(100 * time.Millisecond) // Give the server time to start

	conn1, err := net.Dial("tcp", "localhost:8082")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn1.Close()

	conn2, err := net.Dial("tcp", "localhost:8082")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn2.Close()

	// Simulate client 1 sending a message
	go func() {
		conn1.Write([]byte("Alice\n"))
		time.Sleep(100 * time.Millisecond) // Wait for the server to process
		conn1.Write([]byte("Hello everyone!\n"))
	}()

	// Read the message from client 2
	buffer := make([]byte, 1024)
	n, err := conn2.Read(buffer)
	if err != nil {
		t.Fatalf("Failed to read from server: %v", err)
	}

	expectedMessage := "[Alice][Hello everyone!]: Hello everyone!\n"
	if string(buffer[:n]) != expectedMessage {
		t.Errorf("Expected message %s, got %s", expectedMessage, string(buffer[:n]))
	}

	//server.quitch <- struct{}{} // Signal server to shut down
}

func TestBroadcast(t *testing.T) {
	s := server.NewServer("8083", defaultMaxClients, false)
	go s.Run()
	time.Sleep(100 * time.Millisecond) // Give the server time to start

	conn1, err := net.Dial("tcp", "localhost:8083")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn1.Close()

	conn2, err := net.Dial("tcp", "localhost:8083")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn2.Close()

	// Simulate client 1 sending a message
	go func() {
		conn1.Write([]byte("Bob\n"))
		time.Sleep(100 * time.Millisecond) // Wait for the server to process
		conn1.Write([]byte("Hi there!\n"))
	}()

	// Read the message from client 2
	buffer := make([]byte, 1024)
	n, err := conn2.Read(buffer)
	if err != nil {
		t.Fatalf("Failed to read from server: %v", err)
	}

	expectedMessage := "[Bob][Hi there!]: Hi there!\n"
	if string(buffer[:n]) != expectedMessage {
		t.Errorf("Expected message %s, got %s", expectedMessage, string(buffer[:n]))
	}

	//server.quitch <- struct{}{} // Signal server to shut down
}

func TestServerShutdown(t *testing.T) {
	s := server.NewServer("8084", defaultMaxClients, false)
	go s.Run()
	time.Sleep(100 * time.Millisecond) // Give the server time to start

	// Signal server to shut down
	//server.quitch <- struct{}{}
	time.Sleep(100 * time.Millisecond) // Wait for shutdown
}
