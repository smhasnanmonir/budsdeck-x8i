// BudsDeck is a companion app for the HONOR CHOICE Earbuds X8i, built with MyGo.
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"

	"budsdeck/internal/app"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
	"budsdeck/internal/transport/winrt"
	"budsdeck/internal/ui/flow"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	// The simulator feels alive in the real app; tests use zero delays.
	demoTransport := demo.New(demo.Options{
		ConnectDelay: 160 * time.Millisecond,
		WriteDelay:   220 * time.Millisecond,
	})
	runtime := transport.Runtime{
		Discover:   winrt.Discover,
		Transport:  winrt.New(),
		Demo:       demoTransport,
		DemoDevice: demo.Device(),
	}
	application := app.New(runtime, app.Options{})

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:         "BudsDeck",
			Width:         1240,
			Height:        840,
			MinWidth:      1120,
			MinHeight:     720,
			TitleBarStyle: mygo.TitleBarHidden,
			StateKey:      "main",
			Content:       flow.Root(application),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
