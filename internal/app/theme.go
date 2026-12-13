package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The window follows the desktop's light or dark appearance. Both themes use
// the same quiet paper-and-ink palette as the prototype, with the green accent
// for the actions that write a file.
func lightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#F1F3EF")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F4F6F2")
	t.SurfacePressed = s.Hex("#E8ECE6")
	t.Border = s.Hex("#DFE3DC")
	t.Text = s.Hex("#1A1E1C")
	t.TextMuted = s.Hex("#59635E")
	t.Accent = s.Hex("#0B6B4F")
	t.AccentHover = s.Hex("#095A42")
	t.AccentPressed = s.Hex("#074B37")
	t.AccentText = s.Hex("#FFFFFF")
	t.Selection = s.RGBA(11, 107, 79, 0.16)
	t.Focus = s.RGBA(11, 107, 79, 0.55)
	t.Danger = s.Hex("#B3261E")
	t.Warning = s.Hex("#8A5300")
	t.Success = s.Hex("#2F7A56")
	t.Scrollbar = s.Hex("#C3C9C2")
	t.Radius = 6
	t.FontSize = 13
	t.Spacing = 4
	t.TooltipDelay = 0
	return t
}

func darkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#161A18")
	t.Surface = s.Hex("#1E2420")
	t.SurfaceHover = s.Hex("#262D28")
	t.SurfacePressed = s.Hex("#2E3631")
	t.Border = s.Hex("#313A34")
	t.Text = s.Hex("#E7ECE8")
	t.TextMuted = s.Hex("#9AA9A0")
	t.Accent = s.Hex("#66C2A0")
	t.AccentHover = s.Hex("#7FD0B1")
	t.AccentPressed = s.Hex("#97DDC1")
	t.AccentText = s.Hex("#0E1A14")
	t.Selection = s.RGBA(102, 194, 160, 0.24)
	t.Focus = s.RGBA(102, 194, 160, 0.65)
	t.Danger = s.Hex("#EF8A84")
	t.Warning = s.Hex("#E0B36A")
	t.Success = s.Hex("#8FD3AE")
	t.Scrollbar = s.Hex("#445049")
	t.Radius = 6
	t.FontSize = 13
	t.Spacing = 4
	t.TooltipDelay = 0
	return t
}
