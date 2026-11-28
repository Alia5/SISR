package battery

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestLevelString(t *testing.T) {
	tests := []struct {
		level Level
		want  string
	}{
		{Level{Name: "Steam Controller", Percent: 85}, "Steam Controller: 85%"},
		{Level{Name: "Steam Controller", Percent: 42, State: Charging}, "Steam Controller: 42% (charging)"},
		{Level{Name: "Steam Controller", Percent: 100, State: Charged}, "Steam Controller: 100% (charged)"},
		{Level{Percent: 50}, "Controller: 50%"},
	}
	for _, tt := range tests {
		if got := tt.level.String(); got != tt.want {
			t.Errorf("%+v.String() = %q, want %q", tt.level, got, tt.want)
		}
	}
}

func TestCompareSortsLowestFirst(t *testing.T) {
	levels := []Level{
		{Name: "B", Percent: 80},
		{Name: "A", Percent: 80, State: Charging},
		{Name: "C", Percent: 15},
		{Name: "A", Percent: 80},
	}
	slices.SortFunc(levels, Compare)

	want := []Level{
		{Name: "C", Percent: 15},
		{Name: "A", Percent: 80},
		{Name: "A", Percent: 80, State: Charging},
		{Name: "B", Percent: 80},
	}
	if !slices.Equal(levels, want) {
		t.Errorf("sorted levels = %+v, want %+v", levels, want)
	}
}

func TestTooltip(t *testing.T) {
	const title = "SISR - Steam Input System Redirector"

	if got := Tooltip(title, nil); got != title {
		t.Errorf("Tooltip without levels = %q, want %q", got, title)
	}

	got := Tooltip(title, []Level{
		{Name: "Steam Controller", Percent: 15},
		{Name: "DualSense Wireless Controller", Percent: 80, State: Charging},
	})
	want := title + "\nSteam Controller: 15%\nDualSense Wireless Controller: 80% (charging)"
	if got != want {
		t.Errorf("Tooltip = %q, want %q", got, want)
	}
}

func TestTooltipFitsWindowsLimit(t *testing.T) {
	const title = "SISR - Steam Input System Redirector"
	levels := make([]Level, 6)
	for i := range levels {
		levels[i] = Level{Name: "DualSense Edge Wireless Controller", Percent: 10 * i}
	}

	got := Tooltip(title, levels)
	if n := len(utf16.Encode([]rune(got))); n > maxTooltipLen {
		t.Errorf("Tooltip is %d UTF-16 code units long, want at most %d", n, maxTooltipLen)
	}
	if !strings.HasPrefix(got, title+"\n") || !strings.HasSuffix(got, "…") {
		t.Errorf("Tooltip = %q, want the title followed by truncated levels", got)
	}
}

func TestTruncateUTF16(t *testing.T) {
	tests := []struct {
		name  string
		input string
		limit int
		want  string
	}{
		{"fits", "abc", 3, "abc"},
		{"too long", "abcd", 3, "ab…"},
		{"surrogate pairs", "🎮🎮🎮", 4, "🎮…"},
		{"no split surrogate pair", "a🎮🎮", 4, "a🎮…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateUTF16(tt.input, tt.limit)
			if got != tt.want {
				t.Errorf("truncateUTF16(%q, %d) = %q, want %q", tt.input, tt.limit, got, tt.want)
			}
			if n := len(utf16.Encode([]rune(got))); n > tt.limit {
				t.Errorf("truncateUTF16(%q, %d) is %d UTF-16 code units long", tt.input, tt.limit, n)
			}
		})
	}
}
