package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"
)

const (
	defaultMaxClients = 10
	defaultPort       = "8989"
)

// type Group struct {
// 	name         string
// 	clients      map[net.Conn]Client
// 	clientsMutex sync.Mutex
// 	history      []string
// 	historyMutex sync.Mutex
// 	maxClients   int
// }

type Client struct {
	name string
	conn net.Conn
}

type Server struct {
	clients      map[net.Conn]Client
	port         string
	ln           net.Listener
	quitch       chan struct{}
	msgch        chan string
	clientsMutex sync.Mutex
	history      []string
	historyMutex sync.Mutex
	maxClients   int
	//groups       map[string]Group
}

func NewServer(port string) *Server {
	return &Server{
		port:       port,
		quitch:     make(chan struct{}),
		msgch:      make(chan string, 10),
		clients:    make(map[net.Conn]Client),
		maxClients: 10,
		//groups:     make(map[string]Group),
	}
}

func (server *Server) Start() error {
	ln, err := net.Listen("tcp", ":"+server.port)
	if err != nil {
		return err
	}
	defer ln.Close()
	server.ln = ln

	go server.broadcast()

	go server.acceptLoop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	select {
	case <-sigCh:
		fmt.Println("Shutting down server...")
		close(server.quitch)
	case <-server.quitch:
	}

	// Notify clients of server shutting down
	server.clientsMutex.Lock()
	for _, client := range server.clients {
		client.conn.Write([]byte("Server is shutting down.\n"))
		client.conn.Close()
	}
	server.clientsMutex.Unlock()

	return nil
}

func (server *Server) broadcast() {
	for msg := range server.msgch {
		server.clientsMutex.Lock()
		for _, client := range server.clients {
			client.conn.Write([]byte(msg + "\n"))
		}
		server.clientsMutex.Unlock()
	}
}

func (server *Server) acceptLoop() {
	for {
		conn, err := server.ln.Accept()
		if err != nil {
			select {
			case <-server.quitch:
				return
			default:
				log.Println("Failed to accept connection:", err)
			}
			continue
		}

		server.clientsMutex.Lock()
		if len(server.clients) >= server.maxClients {
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			server.clientsMutex.Unlock()
			continue
		}
		server.clientsMutex.Unlock()

		go server.handleClient(conn)
	}
}

func (server *Server) handleClient(conn net.Conn) {
	defer conn.Close()

	data, err := os.ReadFile("welcome.txt")
	if err != nil {
		conn.Write([]byte("[ENTER YOUR NAME]: \n"))
	} else {
		conn.Write(data)
	}

	name := ""
	client := Client{name: name, conn: conn}
	scanner := bufio.NewScanner(conn)

	for name == "" {
		if !scanner.Scan() {
			continue
		}
		name = strings.TrimSpace(scanner.Text())

		if server.nameClient(name, &client) {
			break
		} else {
			conn.Write([]byte("[ENTER YOUR NAME]: \n"))
			name = ""
		}
	}

	server.clientsMutex.Lock()
	server.clients[conn] = client
	server.clientsMutex.Unlock()

	// server.createOrSwitchGroup("general")

	server.sendHistory(conn)

	server.announce(fmt.Sprintf("%s has joined the chat", name))

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}

		if strings.HasPrefix(text, "/name ") {
			previousName := client.name
			name = text[len("/name "):]
			if server.nameClient(name, &client) {
				server.announce(fmt.Sprintf("%s has changed name to %s", previousName, name))
			} else {
				conn.Write([]byte("Could not change name.\n"))
			}
		} else if strings.HasPrefix(text, "/join ") {
			fmt.Println("todo join")
		} else {
			msg := formatMessage(client.name, text)
			server.saveMessage(msg)
			server.msgch <- msg
		}
	}

	server.clientsMutex.Lock()
	delete(server.clients, conn)
	server.clientsMutex.Unlock()
	server.announce(fmt.Sprintf("%s has left the chat", name))
}

// func (server *Server) createOrSwitchGroup(groupName string) *Group {
// 	if group, exists := server.groups[groupName]; exists {
// 		return &group
// 	}

// 	newGroup := &Group{
// 		name:       groupName,
// 		clients:    make(map[net.Conn]Client),
// 		maxClients: server.maxClients,
// 	}
// 	server.groups[groupName] = *newGroup
// 	return newGroup
// }

func (server *Server) nameClient(name string, client *Client) bool {
	if name == "" {
		client.conn.Write([]byte("Name cannot be empty.\n"))
		return false
	}
	if name == client.name {
		client.conn.Write([]byte("New name cannot be the same as previous name.\n"))
		return false
	}

	server.clientsMutex.Lock()
	for _, c := range server.clients {
		if c.name == name {
			server.clientsMutex.Unlock()
			client.conn.Write([]byte("Name already taken.\n"))
			return false
		}
	}
	server.clientsMutex.Unlock()

	client.name = name
	return true
}

func formatMessage(name, message string) string {
	return fmt.Sprintf("[%s][%s]: %s", time.Now().Format("2006-01-02 15:04:05"), name, message)
}

func (server *Server) saveMessage(msg string) {
	server.historyMutex.Lock()
	defer server.historyMutex.Unlock()
	server.history = append(server.history, msg)
}

func (server *Server) sendHistory(conn net.Conn) {
	server.historyMutex.Lock()
	defer server.historyMutex.Unlock()
	for _, msg := range server.history {
		conn.Write([]byte(msg + "\n"))
	}
}

func (server *Server) announce(msg string) {
	fullMsg := fmt.Sprintf("[%s][Server]: %s", time.Now().Format("2006-01-02 15:04:05"), msg)
	server.saveMessage(fullMsg) //save message in history
	server.msgch <- fullMsg     // add message to channel
	fmt.Println(fullMsg)        // print message on server side
}

func main() {
	args := os.Args[1:]

	var port string
	if len(args) == 0 {
		port = defaultPort
	} else if len(args) == 1 {
		var p int
		_, err := fmt.Sscanf(args[0], "%d", &p)
		if err != nil || p < 1024 || p > 65536 {
			fmt.Printf("[WARNING]: Invalid port %s\n", args[0])
			port = defaultPort
		} else {
			port = args[0]
		}
	} else {
		fmt.Println("[USAGE]: go run . $port")
		return
	}

	server := NewServer(port)
	fmt.Printf("Listening to port: %s\n", port)

	err := server.Start()
	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("Server shut down cleanly.")
	}
}
