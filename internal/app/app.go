package app

import (
	"context"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/shyim/cloudflare-tui/internal/cloudflare"
	"github.com/shyim/cloudflare-tui/internal/ui"
)

// View represents a named view in the application
type View string

const (
	ViewZones   View = "zones"
	ViewRecords View = "records"
	ViewDialog  View = "dialog"
)

// App is the main application
type App struct {
	*tview.Application
	pages       *tview.Pages
	mainPages   *tview.Pages
	header      *ui.Header
	footer      *ui.Footer
	zonesView   *ui.ZonesView
	recordsView *ui.RecordsView
	client      *cloudflare.Client
	currentView View
	filterMode  bool
	dialogOpen  bool
	filterInput *tview.InputField
}

// New creates a new application instance
func New(token string) (*App, error) {
	client, err := cloudflare.NewClient(token)
	if err != nil {
		return nil, err
	}

	app := &App{
		Application: tview.NewApplication(),
		pages:       tview.NewPages(),
		header:      ui.NewHeader(),
		footer:      ui.NewFooter(),
		client:      client,
		currentView: ViewZones,
	}

	app.zonesView = ui.NewZonesView(client)
	app.recordsView = ui.NewRecordsView(client)

	app.setupLayout()
	app.setupKeyBindings()

	return app, nil
}

// setupLayout creates the main layout
func (a *App) setupLayout() {
	// Create filter input
	a.filterInput = tview.NewInputField()
	a.filterInput.SetLabel(" /")
	a.filterInput.SetLabelColor(ui.ColorTitle)
	a.filterInput.SetFieldBackgroundColor(tcell.ColorDarkSlateGray)
	a.filterInput.SetFieldTextColor(tcell.ColorWhite)
	a.filterInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter || key == tcell.KeyEscape {
			a.filterMode = false
			a.updateFilter()
			a.mainPages.HidePage("filter")
			a.SetFocus(a.getCurrentPrimitive())
		}
	})
	a.filterInput.SetChangedFunc(func(text string) {
		a.updateFilter()
	})

	// Main layout
	mainFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	mainFlex.AddItem(a.header, 1, 0, false)

	// Content area with pages
	a.pages.AddPage(string(ViewZones), a.zonesView, true, true)
	a.pages.AddPage(string(ViewRecords), a.recordsView, true, false)

	mainFlex.AddItem(a.pages, 0, 1, true)
	mainFlex.AddItem(a.footer, 1, 0, false)

	// Wrap in another flex for filter
	outerFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	outerFlex.AddItem(mainFlex, 0, 1, true)

	// Filter input at bottom (hidden initially)
	filterFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	filterFlex.AddItem(a.filterInput, 1, 0, true)

	a.mainPages = tview.NewPages()
	a.mainPages.AddPage("main", outerFlex, true, true)
	a.mainPages.AddPage("filter", filterFlex, true, false)

	a.SetRoot(a.mainPages, true)

	// Set up zone selection handler
	a.zonesView.SetSelectHandler(func(zone cloudflare.Zone) {
		a.showRecords(&zone)
	})

	// Initial header
	a.header.SetTitle("Zones", "")
	a.footer.SetHints(a.zonesView.Hints())
}

// setupKeyBindings sets up global key bindings
func (a *App) setupKeyBindings() {
	a.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// If in filter mode or dialog open, let them handle keys
		if a.filterMode || a.dialogOpen {
			return event
		}

		switch event.Key() {
		case tcell.KeyEscape:
			if a.currentView == ViewRecords {
				a.showZones()
				return nil
			}
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				a.Stop()
				return nil
			case '/':
				a.startFilter()
				return nil
			case 'r':
				a.refresh()
				return nil
			case 'a':
				if a.currentView == ViewRecords {
					a.showAddRecordDialog()
					return nil
				}
			case 'd':
				if a.currentView == ViewRecords {
					a.showDeleteRecordDialog()
					return nil
				}
			case '?':
				a.showHelp()
				return nil
			}
		case tcell.KeyEnter:
			if a.currentView == ViewRecords {
				a.showEditRecordDialog()
				return nil
			}
		}

		return event
	})
}

// showZones switches to the zones view
func (a *App) showZones() {
	a.currentView = ViewZones
	a.pages.SwitchToPage(string(ViewZones))
	a.header.SetTitle("Zones", "")
	a.footer.SetHints(a.zonesView.Hints())
	a.SetFocus(a.zonesView.GetTable())
}

// showRecords switches to the records view for a zone
func (a *App) showRecords(zone *cloudflare.Zone) {
	a.currentView = ViewRecords
	a.recordsView.SetZone(zone)

	go func() {
		ctx := context.Background()
		if err := a.recordsView.Load(ctx); err != nil {
			a.QueueUpdateDraw(func() {
				a.footer.SetStatus("Error: "+err.Error(), true)
			})
			return
		}
		a.QueueUpdateDraw(func() {
			a.pages.SwitchToPage(string(ViewRecords))
			a.header.SetTitle("DNS Records", zone.Name)
			a.footer.SetHints(a.recordsView.Hints())
			a.SetFocus(a.recordsView.GetTable())
		})
	}()
}

// startFilter starts filter mode
func (a *App) startFilter() {
	a.filterMode = true
	a.filterInput.SetText("")
	a.mainPages.ShowPage("filter")
	a.SetFocus(a.filterInput)
}

// updateFilter applies the current filter
func (a *App) updateFilter() {
	text := a.filterInput.GetText()
	switch a.currentView {
	case ViewZones:
		a.zonesView.SetFilter(text)
	case ViewRecords:
		a.recordsView.SetFilter(text)
		a.updateRecordsHeader()
	}
}

// updateRecordsHeader updates the header with filter info
func (a *App) updateRecordsHeader() {
	zone := a.recordsView.GetZone()
	if zone == nil {
		return
	}

	title := zone.Name
	filter := a.recordsView.GetFilter()
	if filter != "" {
		title += " [gray](/" + filter + " - " +
			strconv.Itoa(a.recordsView.GetFilteredCount()) + "/" +
			strconv.Itoa(a.recordsView.GetTotalCount()) + ")[-]"
	}
	a.header.SetTitle("DNS Records", title)
}

// refresh reloads the current view
func (a *App) refresh() {
	go func() {
		ctx := context.Background()
		var err error

		a.QueueUpdateDraw(func() {
			a.footer.SetStatus("Refreshing...", false)
		})

		switch a.currentView {
		case ViewZones:
			err = a.zonesView.Load(ctx)
		case ViewRecords:
			err = a.recordsView.Load(ctx)
		}

		a.QueueUpdateDraw(func() {
			if err != nil {
				a.footer.SetStatus("Error: "+err.Error(), true)
			} else {
				a.footer.SetHints(a.getCurrentHints())
			}
		})
	}()
}

// showAddRecordDialog shows the add record dialog
func (a *App) showAddRecordDialog() {
	zone := a.recordsView.GetZone()
	if zone == nil {
		return
	}

	a.dialogOpen = true
	dialog := ui.NewDNSRecordForm("Add DNS Record", "A", "", "", 1, false, "",
		func(recordType, name, content string, ttl int, proxied bool, comment string) {
			a.createRecord(zone.ID, recordType, name, content, ttl, proxied, comment)
		},
		func() {
			a.dialogOpen = false
			a.pages.RemovePage("dialog")
			a.SetFocus(a.recordsView.GetTable())
		},
	)

	// Center the dialog
	frame := dialog.GetFrame()
	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(frame, 22, 0, true).
			AddItem(nil, 0, 1, false), 80, 0, true).
		AddItem(nil, 0, 1, false)

	a.pages.AddPage("dialog", flex, true, true)
	a.SetFocus(dialog)
}

// showEditRecordDialog shows the edit record dialog
func (a *App) showEditRecordDialog() {
	record := a.recordsView.GetSelectedRecord()
	zone := a.recordsView.GetZone()
	if record == nil || zone == nil {
		return
	}

	a.dialogOpen = true
	dialog := ui.NewDNSRecordForm("Edit DNS Record", record.Type, record.Name, record.Content, record.TTL, record.Proxied, record.Comment,
		func(recordType, name, content string, ttl int, proxied bool, comment string) {
			a.updateRecord(zone.ID, record.ID, recordType, name, content, ttl, proxied, comment)
		},
		func() {
			a.dialogOpen = false
			a.pages.RemovePage("dialog")
			a.SetFocus(a.recordsView.GetTable())
		},
	)

	frame := dialog.GetFrame()
	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(frame, 22, 0, true).
			AddItem(nil, 0, 1, false), 80, 0, true).
		AddItem(nil, 0, 1, false)

	a.pages.AddPage("dialog", flex, true, true)
	a.SetFocus(dialog)
}

// showDeleteRecordDialog shows the delete confirmation dialog
func (a *App) showDeleteRecordDialog() {
	record := a.recordsView.GetSelectedRecord()
	zone := a.recordsView.GetZone()
	if record == nil || zone == nil {
		return
	}

	a.dialogOpen = true
	modal := tview.NewModal().
		SetText("Delete record " + record.Name + "?").
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			if buttonLabel == "Delete" {
				a.deleteRecord(zone.ID, record.ID)
			}
			a.dialogOpen = false
			a.pages.RemovePage("dialog")
			a.SetFocus(a.recordsView.GetTable())
		})

	modal.SetBackgroundColor(tcell.ColorDarkSlateGray)
	modal.SetButtonBackgroundColor(ui.ColorSelected)

	a.pages.AddPage("dialog", modal, true, true)
}

// createRecord creates a new DNS record
func (a *App) createRecord(zoneID, recordType, name, content string, ttl int, proxied bool, comment string) {
	go func() {
		ctx := context.Background()
		record := cloudflare.DNSRecord{
			Type:    recordType,
			Name:    name,
			Content: content,
			TTL:     ttl,
			Proxied: proxied,
			Comment: comment,
		}

		_, err := a.client.CreateDNSRecord(ctx, zoneID, record)
		a.QueueUpdateDraw(func() {
			a.dialogOpen = false
			a.pages.RemovePage("dialog")
			if err != nil {
				a.footer.SetStatus("Error: "+err.Error(), true)
			} else {
				a.footer.SetStatus("Record created", false)
				a.refresh()
			}
			a.SetFocus(a.recordsView.GetTable())
		})
	}()
}

// updateRecord updates an existing DNS record
func (a *App) updateRecord(zoneID, recordID, recordType, name, content string, ttl int, proxied bool, comment string) {
	go func() {
		ctx := context.Background()
		record := cloudflare.DNSRecord{
			ID:      recordID,
			Type:    recordType,
			Name:    name,
			Content: content,
			TTL:     ttl,
			Proxied: proxied,
			Comment: comment,
		}

		_, err := a.client.UpdateDNSRecord(ctx, zoneID, record)
		a.QueueUpdateDraw(func() {
			a.dialogOpen = false
			a.pages.RemovePage("dialog")
			if err != nil {
				a.footer.SetStatus("Error: "+err.Error(), true)
			} else {
				a.footer.SetStatus("Record updated", false)
				a.refresh()
			}
			a.SetFocus(a.recordsView.GetTable())
		})
	}()
}

// deleteRecord deletes a DNS record
func (a *App) deleteRecord(zoneID, recordID string) {
	go func() {
		ctx := context.Background()
		err := a.client.DeleteDNSRecord(ctx, zoneID, recordID)
		a.QueueUpdateDraw(func() {
			if err != nil {
				a.footer.SetStatus("Error: "+err.Error(), true)
			} else {
				a.footer.SetStatus("Record deleted", false)
				a.refresh()
			}
		})
	}()
}

// showHelp shows the help dialog
func (a *App) showHelp() {
	helpText := `[orange::b]Cloudflare TUI Help[-:-:-]

[dodgerblue]Navigation[-]
  Enter     Select zone / Edit record
  Esc       Go back to zones
  j/k       Move down/up (also arrow keys)
  g/G       Go to top/bottom

[dodgerblue]Actions[-]
  a         Add new DNS record
  d         Delete selected record
  e/Enter   Edit selected record
  r         Refresh current view

[dodgerblue]General[-]
  /         Filter items
  ?         Show this help
  q         Quit application

[gray]Press any key to close[-]`

	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetText(helpText).
		SetTextAlign(tview.AlignCenter)

	textView.SetBorder(true).
		SetBorderColor(ui.ColorBorder).
		SetTitle(" Help ").
		SetTitleColor(ui.ColorTitle)

	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 20, 0, true).
			AddItem(nil, 0, 1, false), 50, 0, true).
		AddItem(nil, 0, 1, false)

	a.pages.AddPage("help", flex, true, true)

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		a.pages.RemovePage("help")
		a.SetFocus(a.getCurrentPrimitive())
		return nil
	})

	a.SetFocus(textView)
}

// getCurrentPrimitive returns the current view's focusable primitive
func (a *App) getCurrentPrimitive() tview.Primitive {
	switch a.currentView {
	case ViewZones:
		return a.zonesView.GetTable()
	case ViewRecords:
		return a.recordsView.GetTable()
	}
	return a.zonesView.GetTable()
}

// getCurrentHints returns hints for the current view
func (a *App) getCurrentHints() string {
	switch a.currentView {
	case ViewZones:
		return a.zonesView.Hints()
	case ViewRecords:
		return a.recordsView.Hints()
	}
	return ""
}

// Run starts the application
func (a *App) Run() error {
	// Load zones on startup
	go func() {
		ctx := context.Background()
		if err := a.zonesView.Load(ctx); err != nil {
			a.QueueUpdateDraw(func() {
				a.footer.SetStatus("Error loading zones: "+err.Error(), true)
			})
		} else {
			a.QueueUpdateDraw(func() {
				a.SetFocus(a.zonesView.GetTable())
			})
		}
	}()

	return a.Application.Run()
}

