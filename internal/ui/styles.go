package ui

import "github.com/gdamore/tcell/v2"

// Color scheme inspired by k9s
var (
	ColorTitle      = tcell.ColorOrange
	ColorBorder     = tcell.ColorDodgerBlue
	ColorHighlight  = tcell.ColorAquaMarine
	ColorSelected   = tcell.ColorDodgerBlue
	ColorError      = tcell.ColorRed
	ColorWarning    = tcell.ColorYellow
	ColorInfo       = tcell.ColorLightGreen
	ColorMuted      = tcell.ColorLightSlateGray
	ColorBackground = tcell.ColorDefault
	ColorForeground = tcell.ColorWhite
)

// Status colors for zone/record states
var (
	ColorActive   = tcell.ColorGreen
	ColorPaused   = tcell.ColorYellow
	ColorPending  = tcell.ColorBlue
	ColorProxied  = tcell.ColorLightGreen
	ColorDNSOnly  = tcell.ColorLightSlateGray
)

// Record type colors
var RecordTypeColors = map[string]tcell.Color{
	"A":     tcell.ColorLightGreen,
	"AAAA":  tcell.ColorGreen,
	"CNAME": tcell.ColorLightBlue,
	"MX":    tcell.ColorOrange,
	"TXT":   tcell.ColorYellow,
	"NS":    tcell.ColorPurple,
	"SRV":   tcell.ColorPink,
	"CAA":   tcell.ColorTeal,
}

// GetRecordTypeColor returns the color for a DNS record type
func GetRecordTypeColor(recordType string) tcell.Color {
	if color, ok := RecordTypeColors[recordType]; ok {
		return color
	}
	return ColorForeground
}
