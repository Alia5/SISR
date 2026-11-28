package battery

import (
	"cmp"
	"fmt"
	"strings"
	"unicode/utf16"
)

type State int

const (
	Discharging State = iota
	Charging
	Charged
)

type Level struct {
	Name    string
	Percent int
	State   State
}

// Windows limits tray tooltips to 128 UTF-16 code units, including the terminating NUL
const maxTooltipLen = 127

func Compare(a, b Level) int {
	return cmp.Or(
		cmp.Compare(a.Percent, b.Percent),
		cmp.Compare(a.Name, b.Name),
		cmp.Compare(a.State, b.State),
	)
}

func (l Level) String() string {
	name := l.Name
	if name == "" {
		name = "Controller"
	}
	s := fmt.Sprintf("%s: %d%%", name, l.Percent)
	switch l.State {
	case Charging:
		s += " (charging)"
	case Charged:
		s += " (charged)"
	}
	return s
}

func Tooltip(title string, levels []Level) string {
	lines := []string{title}
	for _, level := range levels {
		lines = append(lines, level.String())
	}
	return truncateUTF16(strings.Join(lines, "\n"), maxTooltipLen)
}

func truncateUTF16(s string, limit int) string {
	if len(utf16.Encode([]rune(s))) <= limit {
		return s
	}
	const ellipsis = '…' // a single UTF-16 code unit
	units := 0
	for i, r := range s {
		units += max(utf16.RuneLen(r), 1)
		if units > limit-utf16.RuneLen(ellipsis) {
			return s[:i] + string(ellipsis)
		}
	}
	return s
}
