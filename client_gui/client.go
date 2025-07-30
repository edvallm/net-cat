// client_gui/client.go
package client_gui

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/jroimartin/gocui"
)

const defaultHost = "127.0.0.1"
const defaultPort = "8989"

// StartClient launches the gocui-based GUI client.
// args can include "--host <host>" or "-h <host>", and "--port <port>" or "-p <port>".
func StartClient(args ...string) {
	// 1) Parse command-line args
	host := defaultHost
	port := defaultPort
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--host", "-h":
			if i+1 < len(args) {
				host = args[i+1]
				i++
			}
		case "--port", "-p":
			if i+1 < len(args) {
				port = args[i+1]
				i++
			}
		default:
			fmt.Printf("Unknown argument %q\n", args[i])
			fmt.Println("Usage: client [--host <host>] [--port <port>]")
			os.Exit(1)
		}
	}
	addr := net.JoinHostPort(host, port)

	// 2) Dial the server
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("Unable to connect to %s: %v", addr, err)
	}
	defer conn.Close()

	// 3) Initialize gocui
	gui, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		log.Panicln(err)
	}
	defer gui.Close()

	// 4) Set layout manager
	gui.SetManagerFunc(layout)

	// 5) Keybindings
	if err := gui.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		log.Panicln(err)
	}
	if err := gui.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, sendMessage(conn)); err != nil {
		log.Panicln(err)
	}

	// 6) Start receive loop
	go receiveLoop(gui, conn)

	// 7) Run the main event loop
	if err := gui.MainLoop(); err != nil && err != gocui.ErrQuit {
		log.Panicln(err)
	}
}
