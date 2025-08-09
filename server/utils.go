package server

import (
	"fmt"
	"net"
	"time"
)

var usableANSIColors = []int{
	30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
	40, 41, 42, 43, 44, 45, 46, 47, 48, 49,
	50, 51, 64, 65, 66, 67, 68, 69, 70, 71,
	72, 73, 74, 75, 76, 77, 78, 79, 80, 81,
	82, 83, 84, 85, 86, 87, 100, 101, 102, 103,
	104, 105, 106, 107, 108, 109, 110, 111, 112, 113,
	114, 115, 116, 117, 118, 119, 120, 121, 122, 123,
	133, 134, 135, 136, 137, 138, 139, 140, 141, 142,
	143, 144, 145, 146, 147, 148, 149, 150, 151, 152,
	153, 154, 155, 156, 157, 158, 167, 168, 169, 170,
	171, 172, 173, 174, 175, 176, 177, 178, 179, 180,
	181, 182, 183, 184, 185, 186, 187, 188, 189, 190,
	191, 202, 203, 204, 205, 206, 207, 208, 209, 210,
	211, 212, 213, 214, 215, 216, 217, 218, 219, 220,
	221, 222, 223, 224, 225,
}

func printInfo(msg string) {
	fmt.Printf("[%s] %s\n", getTimestamp(), msg)
}

func getTimestamp() string {
	return time.Now().Format("2006/01/02 15:04:05")
}

// printUsage prints usage instructions.
func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}

// ------------------ Client Utility Helpers ------------------

func (s *server) registerClient(name string, conn net.Conn) *client {
	clientColor := s.nextANSIColor()
	s.mu.Lock()

	client := &client{
		conn:  conn,
		name:  name,
		color: clientColor,
		group: defaultGroup,
	}

	s.groups[defaultGroup].clients[conn] = client
	s.mu.Unlock()

	return client
}

func (s *server) nextANSIColor() string {
	n := s.getColorSeqAndIncrement()

	idx := (n * 67) % len(usableANSIColors)
	code := usableANSIColors[idx]
	return fmt.Sprintf("\033[38;5;%dm", code)
}

func (s *server) getColorSeqAndIncrement() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.colorSeq
	s.colorSeq++
	return n
}

func (s *server) removeClient(client *client, reason error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	groupName := client.group
	group, exists := s.groups[groupName]
	if exists {
		delete(group.clients, client.conn)
	}

	printInfo(fmt.Sprintf("removed client %s from group %s due to: %v", client.name, groupName, reason))
}

func (s *server) totalClients() int {
	count := 0
	for _, group := range s.groups {
		count += len(group.clients)
	}
	return count
}

// ------------------ Argument / Input Validation ------------------

// IsPortValid checks if the port is a valid number between 1-65535.
func isPortValid(port string) bool {
	var num uint16
	n, err := fmt.Sscanf(port, "%d", &num)
	if err != nil || n != 1 {
		return false
	}
	return num > 0
}
