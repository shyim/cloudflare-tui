package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/shyim/cloudflare-tui/internal/cloudflare"
)

// ZonesView displays the list of DNS zones
type ZonesView struct {
	*tview.Flex
	table     *Table
	client    *cloudflare.Client
	zones     []cloudflare.Zone
	onSelect  func(zone cloudflare.Zone)
	onRefresh func()
	filter    string
}

// NewZonesView creates a new zones view
func NewZonesView(client *cloudflare.Client) *ZonesView {
	v := &ZonesView{
		Flex:   tview.NewFlex(),
		table:  NewTable([]string{"Name", "Status", "Paused"}),
		client: client,
	}

	v.SetDirection(tview.FlexRow)
	v.AddItem(v.table, 0, 1, true)

	return v
}

// SetSelectHandler sets the callback for zone selection
func (v *ZonesView) SetSelectHandler(handler func(zone cloudflare.Zone)) {
	v.onSelect = handler
	v.table.SetSelectedFunc(func(row, col int) {
		idx := row - 1 // Account for header
		if idx >= 0 && idx < len(v.zones) {
			handler(v.zones[idx])
		}
	})
}

// SetRefreshHandler sets the callback for refresh
func (v *ZonesView) SetRefreshHandler(handler func()) {
	v.onRefresh = handler
}

// Load fetches and displays zones
func (v *ZonesView) Load(ctx context.Context) error {
	zones, err := v.client.ListZones(ctx)
	if err != nil {
		return err
	}

	v.zones = zones
	v.render()
	return nil
}

// render displays the zones in the table
func (v *ZonesView) render() {
	v.table.ClearRows()

	for _, zone := range v.zones {
		if v.filter != "" && !containsIgnoreCase(zone.Name, v.filter) {
			continue
		}

		statusColor := ColorActive
		status := zone.Status
		if zone.Status != "active" {
			statusColor = ColorPending
		}

		paused := "No"
		pausedColor := ColorActive
		if zone.Paused {
			paused = "Yes"
			pausedColor = ColorPaused
		}

		v.table.AddColoredRow(
			[]tcell.Color{ColorForeground, statusColor, pausedColor},
			zone.Name, status, paused,
		)
	}

	if v.table.GetRowCount() > 1 {
		v.table.SelectRow(0)
	}
}

// GetTable returns the underlying table
func (v *ZonesView) GetTable() *Table {
	return v.table
}

// SetFilter sets the filter string
func (v *ZonesView) SetFilter(filter string) {
	v.filter = filter
	v.render()
}

// GetZones returns the loaded zones
func (v *ZonesView) GetZones() []cloudflare.Zone {
	return v.zones
}

// GetSelectedZone returns the currently selected zone
func (v *ZonesView) GetSelectedZone() *cloudflare.Zone {
	idx := v.table.GetSelectedRowIndex()
	if idx >= 0 && idx < len(v.zones) {
		return &v.zones[idx]
	}
	return nil
}

// Hints returns the key hints for this view
func (v *ZonesView) Hints() string {
	return fmt.Sprintf("Enter: Select | /: Filter | r: Refresh | q: Quit | ?: Help")
}

// Helper function for case-insensitive contains
func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
