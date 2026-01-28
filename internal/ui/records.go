package ui

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/shyim/cloudflare-tui/internal/cloudflare"
)

// RecordsView displays DNS records for a zone
type RecordsView struct {
	*tview.Flex
	table           *Table
	client          *cloudflare.Client
	zone            *cloudflare.Zone
	records         []cloudflare.DNSRecord
	filteredRecords []cloudflare.DNSRecord
	filter          string
}

// NewRecordsView creates a new records view
func NewRecordsView(client *cloudflare.Client) *RecordsView {
	v := &RecordsView{
		Flex:   tview.NewFlex(),
		table:  NewTable([]string{"Type", "Name", "Content", "TTL", "Proxied"}),
		client: client,
	}

	v.SetDirection(tview.FlexRow)
	v.AddItem(v.table, 0, 1, true)

	return v
}

// SetZone sets the current zone and loads records
func (v *RecordsView) SetZone(zone *cloudflare.Zone) {
	v.zone = zone
}

// Load fetches and displays DNS records
func (v *RecordsView) Load(ctx context.Context) error {
	if v.zone == nil {
		return fmt.Errorf("no zone selected")
	}

	records, err := v.client.ListDNSRecords(ctx, v.zone.ID)
	if err != nil {
		return err
	}

	v.records = records
	v.render()
	return nil
}

// render displays the records in the table
func (v *RecordsView) render() {
	v.table.ClearRows()
	v.filteredRecords = nil

	for _, record := range v.records {
		if v.filter != "" && !containsIgnoreCase(record.Name, v.filter) &&
			!containsIgnoreCase(record.Content, v.filter) &&
			!containsIgnoreCase(record.Type, v.filter) {
			continue
		}

		v.filteredRecords = append(v.filteredRecords, record)

		typeColor := GetRecordTypeColor(record.Type)

		ttl := "Auto"
		if record.TTL != 1 {
			ttl = formatTTL(record.TTL)
		}

		proxied := "No"
		proxiedColor := ColorDNSOnly
		if record.Proxied {
			proxied = "Yes"
			proxiedColor = ColorProxied
		}

		// Truncate content if too long
		content := record.Content
		if len(content) > 50 {
			content = content[:47] + "..."
		}

		v.table.AddColoredRow(
			[]tcell.Color{typeColor, ColorForeground, ColorMuted, ColorForeground, proxiedColor},
			record.Type, record.Name, content, ttl, proxied,
		)
	}

	if v.table.GetRowCount() > 1 {
		v.table.SelectRow(0)
	}
}

// GetTable returns the underlying table
func (v *RecordsView) GetTable() *Table {
	return v.table
}

// SetFilter sets the filter string
func (v *RecordsView) SetFilter(filter string) {
	v.filter = filter
	v.render()
}

// GetSelectedRecord returns the currently selected record
func (v *RecordsView) GetSelectedRecord() *cloudflare.DNSRecord {
	idx := v.table.GetSelectedRowIndex()
	if idx >= 0 && idx < len(v.filteredRecords) {
		return &v.filteredRecords[idx]
	}
	return nil
}

// GetFilter returns the current filter string
func (v *RecordsView) GetFilter() string {
	return v.filter
}

// GetFilteredCount returns the count of filtered records
func (v *RecordsView) GetFilteredCount() int {
	return len(v.filteredRecords)
}

// GetTotalCount returns the total count of records
func (v *RecordsView) GetTotalCount() int {
	return len(v.records)
}

// GetZone returns the current zone
func (v *RecordsView) GetZone() *cloudflare.Zone {
	return v.zone
}

// Hints returns the key hints for this view
func (v *RecordsView) Hints() string {
	return "Enter: Edit | a: Add | d: Delete | /: Filter | r: Refresh | Esc: Back | q: Quit"
}

// formatTTL formats TTL seconds into human-readable format
func formatTTL(seconds int) string {
	if seconds < 60 {
		return strconv.Itoa(seconds) + "s"
	} else if seconds < 3600 {
		return strconv.Itoa(seconds/60) + "m"
	} else if seconds < 86400 {
		return strconv.Itoa(seconds/3600) + "h"
	}
	return strconv.Itoa(seconds/86400) + "d"
}
