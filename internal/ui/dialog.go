package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ConfirmDialog shows a confirmation dialog
type ConfirmDialog struct {
	*tview.Modal
}

// NewConfirmDialog creates a new confirmation dialog
func NewConfirmDialog(title, message string, onConfirm func(), onCancel func()) *ConfirmDialog {
	d := &ConfirmDialog{
		Modal: tview.NewModal(),
	}

	d.SetText(message)
	d.AddButtons([]string{"Yes", "No"})
	d.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonLabel == "Yes" {
			onConfirm()
		} else {
			onCancel()
		}
	})
	d.SetBackgroundColor(ColorBackground)
	d.SetTextColor(ColorForeground)
	d.SetButtonBackgroundColor(ColorSelected)
	d.SetButtonTextColor(tcell.ColorWhite)

	return d
}

// FormDialog shows a form dialog for input
type FormDialog struct {
	*tview.Form
	frame *tview.Frame
}

// NewFormDialog creates a new form dialog
func NewFormDialog(title string) *FormDialog {
	form := tview.NewForm()
	form.SetBorderPadding(1, 1, 2, 2)
	form.SetButtonsAlign(tview.AlignCenter)
	form.SetButtonBackgroundColor(ColorSelected)
	form.SetButtonTextColor(tcell.ColorWhite)
	form.SetFieldBackgroundColor(tcell.ColorDarkSlateGray)
	form.SetFieldTextColor(tcell.ColorWhite)
	form.SetLabelColor(ColorTitle)

	frame := tview.NewFrame(form)
	frame.SetBorders(0, 0, 0, 0, 0, 0)
	frame.AddText(title, true, tview.AlignCenter, ColorTitle)
	frame.SetBorder(true)
	frame.SetBorderColor(ColorBorder)
	frame.SetBackgroundColor(ColorBackground)

	return &FormDialog{
		Form:  form,
		frame: frame,
	}
}

// GetFrame returns the frame containing the form
func (f *FormDialog) GetFrame() *tview.Frame {
	return f.frame
}

// DNSRecordForm creates a form for DNS record input
func NewDNSRecordForm(title string, recordType, name, content string, ttl int, proxied bool, comment string, onSave func(recordType, name, content string, ttl int, proxied bool, comment string), onCancel func()) *FormDialog {
	dialog := NewFormDialog(title)

	recordTypes := []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "CAA"}
	initialIndex := 0
	for i, rt := range recordTypes {
		if rt == recordType {
			initialIndex = i
			break
		}
	}

	ttlOptions := []string{"Auto", "1 min", "5 min", "30 min", "1 hour", "12 hours", "1 day"}
	ttlValues := []int{1, 60, 300, 1800, 3600, 43200, 86400}
	ttlIndex := 0
	for i, v := range ttlValues {
		if v == ttl {
			ttlIndex = i
			break
		}
	}

	var selectedType string = recordType
	var selectedName string = name
	var selectedContent string = content
	var selectedTTL int = ttl
	var selectedProxied bool = proxied
	var selectedComment string = comment

	dialog.AddDropDown("Type", recordTypes, initialIndex, func(option string, index int) {
		selectedType = option
	})
	dialog.AddInputField("Name", name, 60, nil, func(text string) {
		selectedName = text
	})
	dialog.AddInputField("Content", content, 60, nil, func(text string) {
		selectedContent = text
	})
	dialog.AddDropDown("TTL", ttlOptions, ttlIndex, func(option string, index int) {
		selectedTTL = ttlValues[index]
	})
	dialog.AddCheckbox("Proxied", proxied, func(checked bool) {
		selectedProxied = checked
	})
	dialog.AddInputField("Comment", comment, 60, nil, func(text string) {
		selectedComment = text
	})
	dialog.AddButton("Save", func() {
		onSave(selectedType, selectedName, selectedContent, selectedTTL, selectedProxied, selectedComment)
	})
	dialog.AddButton("Cancel", onCancel)

	// Handle Escape key to cancel
	dialog.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			onCancel()
			return nil
		}
		return event
	})

	return dialog
}
