// FieldGo is a local spreadsheet field converter built with MyGo's native UI.
package main

import (
	_ "embed"
	"log"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/FieldGo/internal/app"
)

//go:embed resources/icon.png
var appIcon []byte

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.SetName("FieldGo")
	mygo.App.SetMenu(nil)

	fieldgo := app.New()
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		fieldgo.Focus()
	})
	mygo.App.WhenReady(func() {
		d := mygo.Screen.PrimaryDisplay()
		// MyGo's window Width/Height are physical pixels. Use the physical
		// work area directly so high-DPI displays still get a large window.
		workW := float32(d.WorkArea.Width)
		workH := float32(d.WorkArea.Height)
		width, height := windowSize(workW, workH)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "FieldGo",
			Width:             width,
			Height:            height,
			MinWidth:          640,
			MinHeight:         400,
			StateKey:          "main-v5",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			BackgroundColor:   "#F1F3EF",
			Content:           ui.View(fieldgo.View),
		})
		fieldgo.SetWindow(win)
		_ = win.SetIcon(appIcon)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// windowSize uses the same 90% proportion for any display instead of a fixed
// pixel size, while keeping the app above its minimum usable size.
func windowSize(workW, workH float32) (int, int) {
	width := int(workW * 0.9)
	height := int(workH * 0.9)
	if width < 640 {
		width = int(math.Min(640, float64(workW)))
	}
	if height < 400 {
		height = int(math.Min(400, float64(workH)))
	}
	return width, height
}
