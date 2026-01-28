package ui

import (
	"github.com/rivo/tview"
)

// Footer displays key hints and status messages
type Footer struct {
	*tview.TextView
}

// NewFooter creates a new footer component
func NewFooter() *Footer {
	f := &Footer{
		TextView: tview.NewTextView(),
	}

	f.SetDynamicColors(true)
	f.SetTextAlign(tview.AlignLeft)
	f.SetBorderPadding(0, 0, 1, 0)

	return f
}

// SetHints displays keyboard hints
func (f *Footer) SetHints(hints string) {
	f.SetText("[gray]" + hints + "[-]")
}

// SetStatus displays a status message
func (f *Footer) SetStatus(status string, isError bool) {
	color := "green"
	if isError {
		color = "red"
	}
	f.SetText("[" + color + "]" + status + "[-]")
}
