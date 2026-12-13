// FieldGo is a local spreadsheet field converter built with MyGo's native UI.
package main

import (
	_ "embed"
	"log"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Anymore0010/fieldgo/internal/app"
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
		scale := float32(d.ScaleFactor)
		if scale <= 0 {
			scale = 1
		}
		workW := float32(d.WorkArea.Width) / scale
		workH := float32(d.WorkArea.Height) / scale
		width := int(math.Min(1728, math.Max(640, float64(workW-24))))
		height := int(math.Min(1040, math.Max(400, float64(workH-24))))
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "FieldGo",
			Width:             width,
			Height:            height,
			MinWidth:          640,
			MinHeight:         400,
			StateKey:          "main-v3",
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
