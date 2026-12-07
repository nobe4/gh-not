package config

import "path"

//nolint:gochecknoglobals,mnd,goconst // This is used as a default in a couple of places.
var Defaults = map[string]any{
	"cache.ttl_in_hours": 1,
	"cache.path":         path.Join(StateDir(), "cache.json"),

	"endpoint.all":       true,
	"endpoint.max_retry": 10,
	"endpoint.max_page":  5,
	"endpoint.per_page":  100,

	"enrichment.workers": 1,

	"view.height":   40,
	"view.log_path": path.Join(StateDir(), "debug.log"),

	"rules": []Rule{},

	"keymap.normal.select and move up":   []string{"K"},
	"keymap.normal.select and move down": []string{"J"},

	"keymap.normal.cursor up":       []string{"up", "k"},
	"keymap.normal.cursor down":     []string{"down", "j"},
	"keymap.normal.next page":       []string{"right", "l"},
	"keymap.normal.previous page":   []string{"left", "h"},
	"keymap.normal.go to start":     []string{"home", "g"},
	"keymap.normal.go to end":       []string{"end", "G"},
	"keymap.normal.toggle selected": []string{" "},
	"keymap.normal.select all":      []string{"a"},
	"keymap.normal.select none":     []string{"A"},
	"keymap.normal.open in browser": []string{"o"},
	"keymap.normal.filter mode":     []string{"/"},
	"keymap.normal.command mode":    []string{":"},
	"keymap.normal.toggle help":     []string{"?"},
	"keymap.normal.quit":            []string{"q", "esc"},
	"keymap.normal.force quit":      []string{"ctrl+c"},
	"keymap.filter.filter accept":   []string{"enter"},
	"keymap.filter.filter cancel":   []string{"esc"},
	"keymap.command.command accept": []string{"enter"},
	"keymap.command.command cancel": []string{"esc"},
}
