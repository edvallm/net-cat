package main

import (
	"net-cat/server"
	"os"
)

func main() {
	server.StartServer(os.Args[1:])
}
