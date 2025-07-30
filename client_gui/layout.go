// client_gui/layout.go
package client_gui

import "github.com/jroimartin/gocui"

// layout defines and positions the chat and input views.
func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	// Chat view: spans from row 1 to maxY-4
	if v, err := g.SetView("chat", 0, 1, maxX-1, maxY-4); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " Chat "
		v.Autoscroll = true
	}

	// Input view: bottom two lines
	if v, err := g.SetView("input", 0, maxY-3, maxX-1, maxY-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " Message "
		v.Editable = true
		g.SetCurrentView("input")
	}

	return nil
}
