package config

import (
	"io"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
	kongtoml "github.com/alecthomas/kong-toml"
)

// LoadTOML maps TOML tables to SISR's dotted flag prefixes.
func LoadTOML(r io.Reader) (kong.Resolver, error) {
	resolver, err := kongtoml.Loader(r)
	if err != nil {
		return nil, err
	}
	return tomlResolver{resolver}, nil
}

type tomlResolver struct {
	kong.Resolver
}

// kong-toml joins table names and keys with hyphens. Copy the flag and
// its embedded value so the CLI and other config loaders keep their names.
func tomlFlag(flag *kong.Flag) *kong.Flag {
	f, v := *flag, *flag.Value
	v.Name = strings.ReplaceAll(v.Name, ".", "-")
	f.Value = &v
	return &f
}

func (r tomlResolver) Resolve(ctx *kong.Context, parent *kong.Path, flag *kong.Flag) (any, error) {
	// Prefer existing literal keys such as "window.fullscreen".
	value, err := r.Resolver.Resolve(ctx, parent, flag)
	if err != nil || value != nil || !strings.Contains(flag.Name, ".") {
		return value, err
	}
	return r.Resolver.Resolve(ctx, parent, tomlFlag(flag))
}

func (r tomlResolver) Validate(app *kong.Application) error {
	// Validate both spellings without adding aliases to the CLI.
	model := *app
	root := *app.Node
	model.Node = &root
	root.Flags = slices.Clone(root.Flags)
	err := kong.Visit(app, func(node kong.Visitable, next kong.Next) error {
		if flag, ok := node.(*kong.Flag); ok && strings.Contains(flag.Name, ".") {
			root.Flags = append(root.Flags, tomlFlag(flag))
		}
		return next(nil)
	})
	if err != nil {
		return err
	}
	return r.Resolver.Validate(&model)
}
