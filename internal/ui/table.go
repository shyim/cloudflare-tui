package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Table is a styled table component
type Table struct {
	*tview.Table
	headers []string
}

// NewTable creates a new styled table
func NewTable(headers []string) *Table {
	t := &Table{
		Table:   tview.NewTable(),
		headers: headers,
	}

	t.SetBorders(false)
	t.SetSelectable(true, false)
	t.SetSelectedStyle(tcell.StyleDefault.
		Background(ColorSelected).
		Foreground(tcell.ColorWhite))
	t.SetFixed(1, 0)
	t.SetBorderPadding(0, 0, 1, 1)

	// Set headers
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(ColorTitle).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		if i == 0 {
			cell.SetExpansion(2)
		}
		t.SetCell(0, i, cell)
	}

	return t
}

// ClearRows clears all data rows, keeping headers
func (t *Table) ClearRows() {
	rowCount := t.GetRowCount()
	for i := rowCount - 1; i >= 1; i-- {
		t.RemoveRow(i)
	}
}

// AddRow adds a new row to the table
func (t *Table) AddRow(cells ...string) {
	row := t.GetRowCount()
	for i, content := range cells {
		cell := tview.NewTableCell(content).
			SetAlign(tview.AlignLeft).
			SetExpansion(1)
		if i == 0 {
			cell.SetExpansion(2)
		}
		t.SetCell(row, i, cell)
	}
}

// AddColoredRow adds a new row with custom colors
func (t *Table) AddColoredRow(colors []tcell.Color, cells ...string) {
	row := t.GetRowCount()
	for i, content := range cells {
		color := ColorForeground
		if i < len(colors) && colors[i] != 0 {
			color = colors[i]
		}
		cell := tview.NewTableCell(content).
			SetTextColor(color).
			SetAlign(tview.AlignLeft).
			SetExpansion(1)
		if i == 0 {
			cell.SetExpansion(2)
		}
		t.SetCell(row, i, cell)
	}
}

// GetSelectedRowIndex returns the current selected row (0-indexed, excluding header)
func (t *Table) GetSelectedRowIndex() int {
	row, _ := t.GetSelection()
	return row - 1 // Subtract 1 for header
}

// SelectRow selects a specific row by index (0-indexed, excluding header)
func (t *Table) SelectRow(index int) {
	t.Select(index+1, 0) // Add 1 for header
}
