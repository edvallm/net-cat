package server

import (
	"net"
	"testing"
	"time"
)

// func TestHandleClient(client *client)
// func TestSendHistory(client *client)
// func TestParseMessageOrCommand(client *client, msg string)
// func TestSetUpNewClient(reader *bufio.Reader, client *client) (*client, error)
func TestIsNameTaken(t *testing.T) {
	s, e := spawnServerHelper(t, "18083")
	if e != nil {
		t.Fatalf("Fatal: %s\n", e.Error())
	}
	time.Sleep(100 * time.Millisecond)
	c_action, e := net.Dial("tcp", "localhost:18083")
	if e != nil {
		t.Fatalf("Fatal: %s\n", e.Error())
	}
	c_observer, e := net.Dial("tcp", "localhost:18083")
	if e != nil {
		t.Fatalf("Fatal: %s\n", e.Error())
	}

	c_action.Write([]byte("some_name\n"))
	c_observer.Write([]byte("taken_name\n"))

	time.Sleep(100 * time.Millisecond)

	if !s.isNameTaken("some_name") {
		t.Errorf("Expected some_name to be taken\n")
	}
	if s.isNameTaken("diff_name") {
		t.Errorf("Expected diff_name to be available\n")
	}
	client_action := s.findClientByName("some_name")
	if client_action == nil {
		t.Fatalf("Couldn't find client...\n")
	}

	s.StopServer()
	// s.changeNameCommand(client_action, "name2")
	// if client_action.name != "name2" {
	// 	t.Errorf("Expected name to change to name2 for initially some_name client.")
	// }
}

// func TestApplyNameChange(client *client, name string) userError
