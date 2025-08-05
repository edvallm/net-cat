// client_gui/handlers.go
package client_gui

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/jroimartin/gocui"
)

// quit is called on Ctrl-C and exits the GUI.
func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}

// sendMessage reads the input buffer, sends it over TCP, then clears the input.
func sendMessage(conn net.Conn) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		msg := strings.TrimSpace(v.Buffer())
		if msg != "" {
			fmt.Fprintf(conn, "%s\n", msg)
		}
		v.Clear()
		v.SetCursor(0, 0)
		return nil
	}
}

// receiveLoop continuously reads from the TCP connection and updates the chat view.
func receiveLoop(g *gocui.Gui, conn net.Conn) {
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			// Connection dropped; show notice
			g.Update(func(gui *gocui.Gui) error {
				if chat, err2 := gui.View("chat"); err2 == nil {
					fmt.Fprintln(chat, "\n[Disconnected from server]")
				}
				return nil
			})
			return
		}

		line := strings.TrimSpace(string(buf[:n]))

		if line == "Disconnected from server. Goodbye!" {
			g.Update(func(gui *gocui.Gui) error {
				if chat, err2 := gui.View("chat"); err2 == nil {
					fmt.Fprintln(chat, "\n[Disconnected from server]")
				}
				return nil
			})

			go func() {
				// wait before exiting
				time.Sleep(1500 * time.Millisecond)
				g.Update(func(gui *gocui.Gui) error {
					return gocui.ErrQuit
				})
			}()

			return
		}

		g.Update(func(gui *gocui.Gui) error {
			chat, errView := gui.View("chat")
			if errView != nil {
				return nil
			}

			// Handle clear-screen escape
			if strings.Contains(line, "\033[3J") && strings.Contains(line, "\033[2J") {
				chat.Clear()
				chat.SetOrigin(0, 0)
				return nil
			}

			// Otherwise, append normally
			fmt.Fprintln(chat, line)
			return nil
		})
	}
}
