package command

import (
	"strings"

	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// RendererConfig describes the renderer selection shared by both commands.
type RendererConfig struct {
	Type        string
	SymbolStyle string
	Border      bool
	Debug       bool
	Warnf       func(format string, args ...any)
}

func (cfg RendererConfig) warnf(format string, args ...any) {
	if cfg.Warnf != nil {
		cfg.Warnf(format, args...)
	}
}

// NewRendition builds the base rendition for the requested symbol style,
// border mode, and renderer type.
func NewRendition(cfg RendererConfig) tw.Rendition {
	selectedSymbols, ok := tw.ParseSymbols(cfg.SymbolStyle)
	if !ok {
		cfg.warnf("Default symbol style '%s', using default (Light).", cfg.SymbolStyle)
		selectedSymbols = tw.NewSymbols(tw.StyleLight)
	}

	borderCfg := tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off}
	linesCfg := tw.Lines{ShowTop: tw.Off, ShowBottom: tw.Off, ShowHeaderLine: tw.Off, ShowFooterLine: tw.Off}
	separatorsCfg := tw.Separators{BetweenColumns: tw.Off, ShowHeader: tw.Off, ShowFooter: tw.Off, BetweenRows: tw.Off}

	if cfg.Border {
		borderCfg = tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On}
		linesCfg = tw.Lines{ShowTop: tw.On, ShowBottom: tw.On, ShowHeaderLine: tw.On, ShowFooterLine: tw.On}
		separatorsCfg = tw.Separators{ShowHeader: tw.On, ShowFooter: tw.On, BetweenRows: tw.Off, BetweenColumns: tw.On}
	}

	switch strings.ToLower(cfg.Type) {
	case "markdown":
		selectedSymbols = tw.NewSymbols(tw.StyleMarkdown)
		borderCfg = tw.Border{Left: tw.On, Right: tw.On, Top: tw.Off, Bottom: tw.Off}
		linesCfg = tw.Lines{ShowTop: tw.Off, ShowBottom: tw.Off, ShowHeaderLine: tw.On, ShowFooterLine: tw.Off}
		separatorsCfg = tw.Separators{BetweenColumns: tw.On, ShowHeader: tw.On, BetweenRows: tw.Off, ShowFooter: tw.Off}
		if !cfg.Border {
			borderCfg = tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off}
			linesCfg.ShowHeaderLine = tw.Off
			separatorsCfg.BetweenColumns = tw.Off
		}
	case "html", "svg":
		borderCfg = tw.Border{}
		linesCfg = tw.Lines{}
		separatorsCfg = tw.Separators{}
		selectedSymbols = tw.NewSymbols(tw.StyleNone)
	}

	return tw.Rendition{
		Borders:  borderCfg,
		Settings: tw.Settings{Separators: separatorsCfg, Lines: linesCfg, CompactMode: tw.Off},
		Symbols:  selectedSymbols,
	}
}

// NewRenderer builds the renderer selected by Type with the shared rendition.
func NewRenderer(cfg RendererConfig) tw.Renderer {
	rendition := NewRendition(cfg)

	switch strings.ToLower(cfg.Type) {
	case "markdown":
		return renderer.NewMarkdown(rendition)
	case "html":
		return renderer.NewHTML(renderer.HTMLConfig{EscapeContent: true})
	case "svg":
		return renderer.NewSVG(renderer.SVGConfig{FontSize: 12, Padding: 5, Debug: cfg.Debug})
	case "colorized":
		selectedRenderer := renderer.NewColorized()
		selectedRenderer.Rendition(rendition)
		return selectedRenderer
	case "ocean":
		selectedRenderer := renderer.NewOcean()
		selectedRenderer.Rendition(rendition)
		return selectedRenderer
	case "blueprint":
		fallthrough
	default:
		if cfg.Type != "" && strings.ToLower(cfg.Type) != "blueprint" {
			cfg.warnf("Default renderer type '%s', using Blueprint.", cfg.Type)
		}
		return renderer.NewBlueprint(rendition)
	}
}

// IsGraphicalRenderer reports whether the renderer manages its own output
// structure without surrounding CLI newlines.
func IsGraphicalRenderer(rendererName string) bool {
	name := strings.ToLower(rendererName)
	return name == "html" || name == "svg"
}
