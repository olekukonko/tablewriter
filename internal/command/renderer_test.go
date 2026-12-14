package command

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestIsGraphicalRenderer(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "html", want: true},
		{name: "HTML", want: true},
		{name: "svg", want: true},
		{name: "SVG", want: true},
		{name: "blueprint", want: false},
		{name: "markdown", want: false},
		{name: "", want: false},
	}
	for _, tc := range tests {
		if got := IsGraphicalRenderer(tc.name); got != tc.want {
			t.Fatalf("IsGraphicalRenderer(%q)=%v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestNewRendererAppliesRendition(t *testing.T) {
	for _, rendererType := range []string{"blueprint", "colorized", "ocean"} {
		t.Run(rendererType, func(t *testing.T) {
			got := NewRenderer(RendererConfig{Type: rendererType, SymbolStyle: "ascii", Border: true})
			cfg := got.Config()
			if cfg.Symbols == nil || cfg.Symbols.Column() != "|" {
				t.Fatalf("Config symbols=%#v, want ascii column", cfg.Symbols)
			}
			if cfg.Borders.Left != tw.On || cfg.Borders.Right != tw.On {
				t.Fatalf("Config borders=%#v, want left and right On", cfg.Borders)
			}
		})
	}
}

func TestNewRendererTypes(t *testing.T) {
	tests := []struct {
		name         string
		rendererType string
		wantType     any
	}{
		{name: "blueprint", rendererType: "blueprint", wantType: (*renderer.Blueprint)(nil)},
		{name: "default", rendererType: "", wantType: (*renderer.Blueprint)(nil)},
		{name: "markdown", rendererType: "markdown", wantType: (*renderer.Markdown)(nil)},
		{name: "html", rendererType: "HTML", wantType: (*renderer.HTML)(nil)},
		{name: "svg", rendererType: "svg", wantType: (*renderer.SVG)(nil)},
		{name: "colorized", rendererType: "colorized", wantType: (*renderer.Colorized)(nil)},
		{name: "ocean", rendererType: "ocean", wantType: (*renderer.Ocean)(nil)},
		{name: "invalid fallback", rendererType: "bogus", wantType: (*renderer.Blueprint)(nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NewRenderer(RendererConfig{Type: tc.rendererType, SymbolStyle: "ascii", Border: true})
			if reflect.TypeOf(got) != reflect.TypeOf(tc.wantType) {
				t.Fatalf("NewRenderer(%q) type=%T, want %T", tc.rendererType, got, tc.wantType)
			}
		})
	}
}

func TestNewRenditionAndRendererWarnings(t *testing.T) {
	cfg := RendererConfig{
		Type:        "bogus",
		SymbolStyle: "nope",
		Border:      true,
	}

	var warnings []string
	cfg.Warnf = func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}
	it := NewRendition(cfg)
	if it.Symbols == nil || it.Symbols.Column() != "│" {
		t.Fatalf("invalid symbol style did not fall back to light: %#v", it.Symbols)
	}
	if len(warnings) != 1 || warnings[0] != "Default symbol style 'nope', using default (Light)." {
		t.Fatalf("NewRendition() warnings=%#v", warnings)
	}

	warnings = nil
	got := NewRenderer(cfg)
	if reflect.TypeOf(got) != reflect.TypeOf((*renderer.Blueprint)(nil)) {
		t.Fatalf("invalid renderer did not fall back to blueprint: %T", got)
	}
	wantWarnings := []string{
		"Default symbol style 'nope', using default (Light).",
		"Default renderer type 'bogus', using Blueprint.",
	}
	if !reflect.DeepEqual(warnings, wantWarnings) {
		t.Fatalf("NewRenderer() warnings=%#v, want %#v", warnings, wantWarnings)
	}
}

func TestNewRenditionBorderModes(t *testing.T) {
	bordered := NewRendition(RendererConfig{Type: "blueprint", SymbolStyle: "light", Border: true})
	if bordered.Borders.Top != tw.On || bordered.Borders.Bottom != tw.On || bordered.Borders.Left != tw.On || bordered.Borders.Right != tw.On {
		t.Fatalf("bordered Borders=%#v, want all On", bordered.Borders)
	}
	if bordered.Settings.Lines.ShowTop != tw.On || bordered.Settings.Lines.ShowBottom != tw.On ||
		bordered.Settings.Lines.ShowHeaderLine != tw.On || bordered.Settings.Lines.ShowFooterLine != tw.On {
		t.Fatalf("bordered Lines=%#v, want all On", bordered.Settings.Lines)
	}
	if bordered.Settings.Separators.BetweenColumns != tw.On || bordered.Settings.Separators.ShowHeader != tw.On ||
		bordered.Settings.Separators.ShowFooter != tw.On || bordered.Settings.Separators.BetweenRows != tw.Off {
		t.Fatalf("bordered Separators=%#v, unexpected settings", bordered.Settings.Separators)
	}

	plain := NewRendition(RendererConfig{Type: "blueprint", SymbolStyle: "light", Border: false})
	if plain.Borders.Top != tw.Off || plain.Borders.Bottom != tw.Off || plain.Borders.Left != tw.Off || plain.Borders.Right != tw.Off {
		t.Fatalf("plain Borders=%#v, want all Off", plain.Borders)
	}
	if plain.Settings.Lines.ShowTop != tw.Off || plain.Settings.Lines.ShowBottom != tw.Off ||
		plain.Settings.Lines.ShowHeaderLine != tw.Off || plain.Settings.Lines.ShowFooterLine != tw.Off {
		t.Fatalf("plain Lines=%#v, want all Off", plain.Settings.Lines)
	}
	if plain.Settings.Separators.BetweenColumns != tw.Off || plain.Settings.Separators.ShowHeader != tw.Off ||
		plain.Settings.Separators.ShowFooter != tw.Off || plain.Settings.Separators.BetweenRows != tw.Off {
		t.Fatalf("plain Separators=%#v, want all Off", plain.Settings.Separators)
	}
}

func TestNewRenditionGraphicalRenderers(t *testing.T) {
	for _, rendererType := range []string{"html", "svg"} {
		t.Run(rendererType, func(t *testing.T) {
			rendition := NewRendition(RendererConfig{Type: rendererType, SymbolStyle: "light", Border: true})
			if rendition.Borders != (tw.Border{}) {
				t.Fatalf("Borders=%#v, want zero", rendition.Borders)
			}
			if rendition.Settings.Lines != (tw.Lines{}) || rendition.Settings.Separators != (tw.Separators{}) {
				t.Fatalf("Settings=%#v, want zero lines and separators", rendition.Settings)
			}
		})
	}
}

func TestNewRenditionMarkdown(t *testing.T) {
	bordered := NewRendition(RendererConfig{Type: "markdown", SymbolStyle: "ascii", Border: true})
	if bordered.Symbols.Column() != "|" {
		t.Fatalf("markdown Column()=%q, want |", bordered.Symbols.Column())
	}
	if bordered.Borders.Left != tw.On || bordered.Borders.Right != tw.On || bordered.Borders.Top != tw.Off || bordered.Borders.Bottom != tw.Off {
		t.Fatalf("markdown Borders=%#v", bordered.Borders)
	}
	if bordered.Settings.Lines.ShowHeaderLine != tw.On || bordered.Settings.Lines.ShowTop != tw.Off ||
		bordered.Settings.Lines.ShowBottom != tw.Off || bordered.Settings.Lines.ShowFooterLine != tw.Off {
		t.Fatalf("markdown Lines=%#v", bordered.Settings.Lines)
	}
	if bordered.Settings.Separators.BetweenColumns != tw.On || bordered.Settings.Separators.ShowHeader != tw.On ||
		bordered.Settings.Separators.ShowFooter != tw.Off || bordered.Settings.Separators.BetweenRows != tw.Off {
		t.Fatalf("markdown Separators=%#v", bordered.Settings.Separators)
	}

	plain := NewRendition(RendererConfig{Type: "markdown", SymbolStyle: "ascii", Border: false})
	if plain.Borders.Left != tw.Off || plain.Borders.Right != tw.Off {
		t.Fatalf("markdown plain Borders=%#v, want off", plain.Borders)
	}
	if plain.Settings.Lines.ShowHeaderLine != tw.Off || plain.Settings.Separators.BetweenColumns != tw.Off {
		t.Fatalf("markdown plain Lines/Separators not disabled: %#v %#v", plain.Settings.Lines, plain.Settings.Separators)
	}
}

func TestNewRenditionSymbolStyles(t *testing.T) {
	tests := []struct {
		style      string
		wantColumn string
	}{
		{style: "light", wantColumn: "│"},
		{style: "ascii", wantColumn: "|"},
		{style: "heavy", wantColumn: "┃"},
		{style: "double", wantColumn: "║"},
		{style: "markdown", wantColumn: "|"},
	}
	for _, tc := range tests {
		t.Run(tc.style, func(t *testing.T) {
			rendition := NewRendition(RendererConfig{
				Type:        "blueprint",
				SymbolStyle: tc.style,
				Border:      true,
			})
			if rendition.Symbols == nil {
				t.Fatalf("Symbols=nil")
			}
			if got := rendition.Symbols.Column(); got != tc.wantColumn {
				t.Fatalf("Column()=%q, want %q", got, tc.wantColumn)
			}
		})
	}
}
