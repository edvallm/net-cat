package main

import (
	"fmt"
	"os"

	"net-cat/client_gui" // import path for the GUI client code
	"net-cat/server"     // import path for your server package
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [server|client] [options]")
		os.Exit(1)
	}

	if os.Args[1] == "client" {
		client_gui.StartClient(os.Args[2:]...)
	} else {
		server.StartServer(os.Args[1:]...)
	}

	// mode := os.Args[1]
	// args := os.Args[2:]

	// switch mode {
	// case "server":
	// 	// pass the rest of args to StartServer
	// 	// e.g. --color, -c, or a custom port
	// 	server.StartServer(args...)

	// case "client":
	// 	// launch your gocui‐based client
	// 	// you can pass host/port flags here as you like
	// 	client_gui.StartClient(args...)

	// default:
	// 	fmt.Printf("Unknown mode %q\n", mode)
	// 	fmt.Println("Usage: net-cat [server|client] [options]")
	// 	os.Exit(1)
	// }
}
