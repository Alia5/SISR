package config

import (
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

func TestTOMLConfig(t *testing.T) {
	for _, tc := range []struct {
		name, input string
	}{
		{"tables", "[window]\nfullscreen = false\nmax-fps = 30\n[log]\nlevel = 'debug'"},
		{"dotted", "window.fullscreen = false\nwindow.max-fps = 30\nlog.level = 'debug'"},
		{"quoted", "'window.fullscreen' = false\n'window.max-fps' = 30\n'log.level' = 'debug'"},
		{"literal wins", "'window.fullscreen' = false\nwindow.fullscreen = true\nwindow.max-fps = 30\nlog.level = 'debug'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cli struct {
				Global `embed:""`
				Run    struct {
					Window `embed:"" prefix:"window."`
				} `cmd:"" default:"withargs"`
			}
			resolver, err := LoadTOML(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			parser, err := kong.New(&cli, kong.Resolvers(resolver))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parser.Parse(nil); err != nil {
				t.Fatal(err)
			}
			if cli.Run.Fullscreen || cli.Run.MaxFPS != 30 || cli.Log.Level != "debug" {
				t.Fatalf("window=%+v, log level=%q", cli.Run.Window, cli.Log.Level)
			}
			if _, err := parser.Parse([]string{"--window.max-fps=45"}); err != nil {
				t.Fatal(err)
			}
			if cli.Run.MaxFPS != 45 {
				t.Fatalf("CLI override lost: got %d fps", cli.Run.MaxFPS)
			}
		})
	}
}

func TestTOMLInvalidSyntax(t *testing.T) {
	if _, err := LoadTOML(strings.NewReader("[window")); err == nil {
		t.Fatal("expected a TOML syntax error")
	}
}

func TestTOMLUnknownKey(t *testing.T) {
	var cli struct {
		Window `embed:"" prefix:"window."`
	}
	resolver, err := LoadTOML(strings.NewReader("[window]\nfulscreen = false"))
	if err != nil {
		t.Fatal(err)
	}
	parser, err := kong.New(&cli, kong.Resolvers(resolver))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse(nil); err == nil || !strings.Contains(err.Error(), "fulscreen") {
		t.Fatalf("expected an error naming the unknown key, got %v", err)
	}
}
