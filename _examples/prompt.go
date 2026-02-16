package main

import (
	"log"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/gocui"
)

func main() {

	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputNormal, SupportOverlaps: true})
	if err != nil {
		log.Panicln(err)
	}
	defer g.Close()

	g.Cursor = true
	g.SetManagerFunc(layout)

	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		log.Panicln(err)
	}

	if err := g.MainLoop(); err != nil && !errors.Is(err, gocui.ErrQuit) {
		log.Panicln(err)
	}

}

func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}

func layout(g *gocui.Gui) error {
	if v, err := g.SetView("prompt", 0, 0, 10, 3, 0); err != nil {
		if !errors.Is(err, gocui.ErrUnknownView) {
			return err
		}
		v.Title = "prompt"
		v.Editable = true
		v.Wrap = true
		_, err := g.SetCurrentView(v.Name())
		if err != nil {
			return err
		}
	}
	return nil
}
