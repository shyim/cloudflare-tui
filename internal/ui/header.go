package ui

import (
	"fmt"

	"github.com/rivo/tview"
)

// Header displays the application title and current context
type Header struct {
	*tview.TextView
}

// NewHeader creates a new header component
func NewHeader() *Header {
	h := &Header{
		TextView: tview.NewTextView(),
	}

	h.SetDynamicColors(true)
	h.SetTextAlign(tview.AlignLeft)
	h.SetBorderPadding(0, 0, 1, 0)

	return h
}

// SetTitle sets the header title with optional context
func (h *Header) SetTitle(title string, context string) {
	text := fmt.Sprintf("[orange::b]Cloudflare TUI[-:-:-] [dodgerblue]%s[-]", title)
	if context != "" {
		text += fmt.Sprintf(" [gray]>[-] [aquamarine]%s[-]", context)
	}
	h.SetText(text)
}
