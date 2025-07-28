package server

import (
	"fmt"
	"net"
	"os"
)

const defaultPort = "8989"

func StartServer() {
	port := defaultPort
	if len(os.Args) == 2 {
		port = os.Args[1]
		var p int
		_, err := fmt.Sscanf(port, "%d", &p)
		if err != nil || p < 1024 || p > 65535 {
			fmt.Println("[warning]: invalid port, using default port 8989")
			port = defaultPort
		} else {
			fmt.Println("using port:", port)
		}
	} else if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	} else {
		fmt.Println("no port provided, using default port 8989")
	}

	chatServer := &Server{
		Groups:       make(map[string]map[net.Conn]*Client),
		ClientGroups: make(map[net.Conn]string),
		GroupHistory: make(map[string][]string),
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("listening on the port :" + port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("connection error:", err)
			continue
		}

		chatServer.Mu.Lock()
		if chatServer.ClientCount >= 10 {
			chatServer.Mu.Unlock()
			conn.Write([]byte("server full. try again later.\n"))
			conn.Close()
			continue
		}
		chatServer.Mu.Unlock()

		go chatServer.handleClient(conn)
	}
}
