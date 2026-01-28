package ui

import "github.com/gdamore/tcell/v2"

// Key bindings used throughout the application
const (
	KeyHelp   = '?'
	KeyQuit   = 'q'
	KeyBack   = tcell.KeyEscape
	KeyEnter  = tcell.KeyEnter
	KeyDelete = 'd'
	KeyAdd    = 'a'
	KeyEdit   = 'e'
	KeyFilter = '/'
)

// KeyAction represents a keyboard action
type KeyAction struct {
	Key         tcell.Key
	Rune        rune
	Description string
	Action      func()
}

// KeyActions is a collection of key actions
type KeyActions []KeyAction

// Hints returns a string representation of all key hints
func (ka KeyActions) Hints() string {
	hints := ""
	for i, action := range ka {
		if i > 0 {
			hints += " | "
		}
		if action.Rune != 0 {
			hints += string(action.Rune) + ": " + action.Description
		} else {
			hints += tcell.KeyNames[action.Key] + ": " + action.Description
		}
	}
	return hints
}
