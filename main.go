package main

import (
	"os"

	"net-cat/client_gui" // import path for the GUI client code
	"net-cat/server"     // import path for your server package
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		client_gui.StartClient(os.Args[2:]...)
	} else {
		server.StartServer(os.Args[1:])
	}

}
