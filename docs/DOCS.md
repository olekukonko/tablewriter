# TableWriter Documentation

This is the consolidated v1 guide for TableWriter. For migrating from the
legacy v0.0.5 API, see [Migration](MIGRATION.md). The original v0.0.5
documentation is preserved in [README_LEGACY.md](README_LEGACY.md).

## Contents

- [Introduction](#introduction)
- [Quickstart](#quickstart)
- [Configuration](#configuration)
- [Rendering](#rendering)
- [Data Input](#data-input)
- [Renderers](#renderers)
- [Width and Truncation](#width-and-truncation)
- [The tw Package](#the-tw-package)
- [csv2table Command-Line Tool](#csv2table-command-line-tool)

## Introduction

TableWriter is a Go library for generating rich text-based tables. It renders
data as ASCII and Unicode tables in the terminal, and can also produce
Markdown, HTML, SVG, and ANSI-colored output from the same table definition.
It fits CLI tools, logs, reports, and anywhere else you need readable
tabular output without reaching for a spreadsheet.

```go
table := tablewriter.NewTable(os.Stdout)
table.Header("Name", "Age", "City")
table.Append([]string{"Alice", "25", "New York"})
table.Append([]string{"Bob", "30", "Boston"})
table.Render()
```

```
┌───────┬─────┬──────────┐
│ NAME  │ AGE │   CITY   │
├───────┼─────┼──────────┤
│ Alice │ 25  │ New York │
│ Bob   │ 30  │ Boston   │
└───────┴─────┴──────────┘
```

### What it does

- **Multi-format rendering.** One table definition renders as ASCII,
  Unicode, Markdown, HTML, SVG, or ANSI-colored text. Pick a renderer when
  you create the table; the data and configuration stay the same.
- **Advanced styling.** Cell merging (vertical, horizontal, both, and
  hierarchical), per-column and global alignment, per-side padding, custom
  border symbols, and captions.
- **Flexible input.** Feed a table from slices, structs, CSV files, CSV
  readers, or a live stream of rows. Struct fields can carry `tw` tags that
  control alignment, width, and padding per column.
- **Streaming.** Rows can be rendered as they arrive, so a long-running job
  can show a live table instead of waiting for all data before printing
  anything.
- **High performance.** Minimal allocations and buffer reuse keep rendering
  cheap even for large tables.
- **Modern Go.** Generics support throughout the helper types (`tw.Mapper`,
  `tw.Slicer`), a type-safe configuration system built on `tw.State` and
  `tw.Align`, and a decoupled `tw.Renderer` interface you can implement
  yourself.

### When to use it

TableWriter shines whenever a program needs to show a human a small-to-medium
set of rows:

- CLI tools printing status, inventory, or query results.
- Log summaries and end-of-run reports.
- Database query output, including `sql.Null*` values, which render
  natively from structs.
- Markdown tables inside generated documentation.
- HTML or SVG tables embedded in web pages and reports.

If your output is a fixed-width report, a dashboard, or a data export,
TableWriter is the right weight: richer than `fmt.Printf` alignment, far
lighter than a full reporting engine.

### Installation

TableWriter requires Go 1.21 or newer. The module is
`github.com/olekukonko/tablewriter`.

Install the latest v1 release:

```bash
go get github.com/olekukonko/tablewriter@latest
```

Or pin the current stable version:

```bash
go get github.com/olekukonko/tablewriter@v1.1.5
```

Then import it:

```go
import (
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)
```

The main package is `tablewriter`. Renderers live in
`github.com/olekukonko/tablewriter/renderer`, and the shared types -
alignment, state, symbols, mappers, and the `Renderer` interface - live in
`github.com/olekukonko/tablewriter/tw`. Width helpers live in
`github.com/olekukonko/tablewriter/pkg/twwidth`.

### Version note

Use the latest v1 release. Avoid `v1.0.0`, which is missing functionality;
`v1.1.x` or newer is recommended.

### How the pieces fit

A table has three layers:

- **Data.** Headers, rows, and footers, added with `Header`, `Append`,
  `Bulk`, and `Footer`. Data can be strings, any value with a `String()`
  method, structs, or CSV records.
- **Configuration.** A `Config` controls behavior and cell layout: alignment,
  wrapping, padding, merging, widths, and trimming. You build it with a
  `Config` struct literal, `Configure`, `With*` options, or the fluent
  `ConfigBuilder`. See [Configuration](#configuration).
- **Rendering.** A `tw.Renderer` turns the configured table into output. The
  default is `renderer.NewBlueprint`, which draws Unicode tables. Swap it
  with `WithRenderer` for Markdown, HTML, SVG, colorized, or streaming
  output. See [Renderers](#renderers).

The next page walks through your first table end to end:
[Quickstart](#quickstart).

## Quickstart

Every table follows the same four steps: create it, configure it (optional),
add data, render it. This page runs through a complete example and explains
what each call does.

### Your first table

```go
package main

import (
	"os"

	"github.com/olekukonko/tablewriter"
)

func main() {
	data := [][]string{
		{"Alice", "25", "New York"},
		{"Bob", "30", "Boston"},
	}

	table := tablewriter.NewTable(os.Stdout)
	table.Header("Name", "Age", "City")
	table.Bulk(data)
	table.Render()
}
```

Run it and you get:

```
┌───────┬─────┬──────────┐
│ NAME  │ AGE │   CITY   │
├───────┼─────┼──────────┤
│ Alice │ 25  │ New York │
│ Bob   │ 30  │ Boston   │
└───────┴─────┴──────────┘
```

Four things happened:

1. `NewTable(os.Stdout)` created a table writing to standard output with
   default settings. It also accepts any number of `With*` options.
2. `Header` set the header row. Headers are auto-formatted to title case by
   default, which is why `Name` prints as `NAME`.
3. `Bulk` added all data rows at once. It accepts a slice of rows - slices
   of strings, slices of `any`, or a slice of structs.
4. `Render` wrote the finished table. It returns an `error`, so check it in
   real code: `if err := table.Render(); err != nil { ... }`.

### Values beyond strings

`NewTable` is the constructor you will use throughout these docs. It takes
the writer plus any number of `With*` options; this example keeps the table
at its defaults and shows that values do not have to be strings:

```go
package main

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

type Age int

func (a Age) String() string {
	return fmt.Sprintf("%d yrs", a)
}

func main() {
	data := [][]any{
		{"Alice", Age(25), "New York"},
		{"Bob", Age(30), "Boston"},
	}

	table := tablewriter.NewTable(os.Stdout)
	table.Header("Name", "Age", "City")
	table.Bulk(data)
	table.Render()
}
```

```
┌───────┬────────┬──────────┐
│ NAME  │  AGE   │   CITY   │
├───────┼────────┼──────────┤
│ Alice │ 25 yrs │ New York │
│ Bob   │ 30 yrs │ Boston   │
└───────┴────────┴──────────┘
```

Two details worth noticing:

- `Header` is variadic: `table.Header("Name", "Age", "City")` works the same
  as passing a slice.
- Values are not limited to strings. `Age(25)` is rendered through its
  `String()` method, so the table shows `25 yrs`. Any value with a
  `String()` method works this way; values with a `Format()` method use
  that instead - `Format()` wins when both exist.

### Adding rows one at a time

Use `Append` when rows arrive one by one, for example inside a loop:

```go
table := tablewriter.NewTable(os.Stdout)
table.Header("Name", "Age", "City")
table.Append([]string{"Alice", "25", "New York"})
table.Append([]string{"Bob", "30", "Boston"})
table.Render()
```

`Append` accepts a single row as a slice, a struct, or a set of variadic
values, and it returns an `error`. `Bulk` is the batch version of the same
idea. Both can be mixed freely - append some rows, bulk-add the rest.

### Adding a footer

`Footer` adds a closing row, typically a total or summary:

```go
table := tablewriter.NewTable(os.Stdout)
table.Header("Item", "Qty", "Price")
table.Append([]string{"Apples", "4", "$2.00"})
table.Append([]string{"Bread", "1", "$3.50"})
table.Footer([]string{"", "Total", "$5.50"})
table.Render()
```

```
┌────────┬───────┬───────┐
│  ITEM  │  QTY  │ PRICE │
├────────┼───────┼───────┤
│ Apples │ 4     │ $2.00 │
│ Bread  │ 1     │ $3.50 │
├────────┼───────┼───────┤
│        │ Total │ $5.50 │
└────────┴───────┴───────┘
```

### Writing somewhere else

The writer is any `io.Writer`. Render into a buffer to capture the output
as a string - useful for tests, for embedding a table inside another
document, or for nested tables:

```go
var buf bytes.Buffer
table := tablewriter.NewTable(&buf)
table.Header("Name", "Age")
table.Append([]string{"Alice", "25"})
table.Render()
fmt.Print(buf.String())
```

### What the defaults give you

A table created with `NewTable(os.Stdout)` and no options renders with the
Blueprint renderer: Unicode borders, centered auto-formatted headers,
left-aligned rows, and a single space of padding on each side of every cell.
Column widths come from the widest cell in each column. That default covers
most cases; when it does not, the next pages show how to change it:

- [Configuration](#configuration) - alignment, wrapping, padding, merging,
  and widths.
- [Rendering](#rendering) - the render lifecycle, streaming, and captions.
- [Renderers](#renderers) - Markdown, HTML, SVG, colorized, and streaming
  output.

## Configuration

TableWriter v1 is configuration-driven: you describe the table you want up
front, and the renderer follows it. There are four ways to configure a
table, from the most explicit to the most convenient. They can be combined -
options passed to `NewTable` apply first, and `Configure` can adjust the
result afterwards.

### The Config struct

`Config` is the root configuration. It has one field per concern:

```go
type Config struct {
	MaxWidth int
	Header   tw.CellConfig
	Row      tw.CellConfig
	Footer   tw.CellConfig
	Debug    bool
	Stream   tw.StreamConfig
	Behavior tw.Behavior
	Widths   tw.CellWidth
	Counter  tw.Counter
}
```

- `MaxWidth` caps the total table width in characters.
- `Header`, `Row`, and `Footer` each hold a `tw.CellConfig` - the same
  template applied to one section of the table.
- `Debug` turns on debug logging; the buffered log is available from
  `Table.Debug()`.
- `Stream` holds a `tw.StreamConfig` for streaming mode.
- `Behavior` holds table-wide behavior: trimming, auto-hiding empty
  columns, header/footer visibility, compact merging, and struct handling.
- `Widths` holds a `tw.CellWidth` for fixed column widths.
- `Counter` holds a `tw.Counter` for line counting.

Pass a finished `Config` with `WithConfig`:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{
			Formatting: tw.CellFormatting{AutoFormat: tw.On},
			Alignment:  tw.CellAlignment{Global: tw.AlignCenter},
		},
		Row: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
		},
		MaxWidth: 80,
		Behavior: tw.Behavior{TrimSpace: tw.On},
	}),
)
```

### CellConfig: one template per section

`tw.CellConfig` standardizes configuration across the header, row, and
footer sections. Each section gets the same set of knobs:

```go
type CellConfig struct {
	Formatting   CellFormatting // wrapping, auto-format
	Padding      CellPadding    // per-side and per-column padding
	Callbacks    CellCallbacks  // per-line callbacks
	Filter       CellFilter     // content filters
	Alignment    CellAlignment  // global and per-column alignment
	ColMaxWidths CellWidth      // per-column maximum widths
	Merging      CellMerging    // merge mode and column scope
}
```

#### Formatting

`tw.CellFormatting` controls how cell text is shaped before rendering:

- `AutoWrap` - an `int` using the `tw.Wrap*` constants: `tw.WrapNormal`
  (word wrap), `tw.WrapTruncate` (cut with an ellipsis),
  `tw.WrapBreak` (break words to fit), or `tw.WrapNone`.
- `AutoFormat` - a `tw.State`: `tw.On` title-cases header text,
  `tw.Off` leaves it alone.

```go
Row: tw.CellConfig{
	Formatting: tw.CellFormatting{
		AutoWrap: tw.WrapNormal,
	},
}
```

#### Alignment

`tw.CellAlignment` sets alignment globally, per column, or both. Per-column
entries override the global value. `tw.Skip` leaves a column on the
section default:

```go
Row: tw.CellConfig{
	Alignment: tw.CellAlignment{
		Global:    tw.AlignLeft,
		PerColumn: []tw.Align{tw.Skip, tw.AlignRight, tw.AlignCenter},
	},
}
```

The `tw.Align` values are `tw.AlignLeft`, `tw.AlignCenter`,
`tw.AlignRight`, and `tw.AlignNone`. `tw.AlignDefault` is an alias for
`tw.AlignLeft`.

#### Padding

`tw.CellPadding` sets the characters around cell content, globally or per
column. `tw.Padding` has `Left`, `Right`, `Top`, and `Bottom` fields plus an
`Overwrite` flag:

```go
Footer: tw.CellConfig{
	Padding: tw.CellPadding{
		Global:    tw.Padding{Left: "*", Right: "*"},
		PerColumn: []tw.Padding{{}, {}, {Bottom: "^"}, {Bottom: "^"}},
	},
}
```

Ready-made presets exist in the `tw` package: `tw.PaddingNone`,
`tw.PaddingDefault`, `tw.BorderNone`, `tw.LinesNone`, and
`tw.SeparatorsNone`.

#### Merging

`tw.CellMerging` has a `Mode` (`tw.MergeNone`, `tw.MergeVertical`,
`tw.MergeHorizontal`, `tw.MergeBoth`, `tw.MergeHierarchical`) and an
optional `ByColumnIndex` mapper that restricts merging to specific columns:

```go
Row: tw.CellConfig{
	Merging: tw.CellMerging{
		Mode:          tw.MergeHierarchical,
		ByColumnIndex: tw.NewMapper[int, bool](),
	},
}
```

See [Width & Truncation](#width-and-truncation) for merging in depth.

#### Widths

`tw.CellWidth` constrains column widths:

```go
type CellWidth struct {
	Global    int
	PerColumn Mapper[int, int]
}
```

Set it per section through `ColMaxWidths`, or table-wide through
`Config.Widths`. `CellWidth.Constrained()` reports whether any limit is
set. See [Width & Truncation](#width-and-truncation).

#### Filters

`tw.CellFilter` transforms cell content at render time. `Global` receives
the whole row; `PerColumn` holds one function per column:

```go
Row: tw.CellConfig{
	Filter: tw.CellFilter{
		PerColumn: []func(string) string{
			strings.ToUpper,
			nil,
			func(s string) string { return "$" + s },
		},
	},
}
```

`tw.CellCallbacks` runs for header, row, and footer content in both batch and
streaming mode. `Global` runs once per rendered content line. `PerColumn` runs
once per rendered content line for each configured column.

### Behavior

`tw.Behavior` controls table-wide behavior:

```go
type Behavior struct {
	AutoHide  State // hide columns that are entirely empty
	TrimSpace State // trim leading and trailing spaces
	TrimLine  State // collapse empty visual lines inside cells
	TrimTab   State // trim leading and trailing tabs
	Header    Control // header visibility
	Footer    Control // footer visibility
	Compact   Compact // compact width calculation for merged cells
	Structs   Struct  // how struct data is processed
}
```

`tw.Control` has a single field, `Hide` - a `tw.State` that hides the
header or footer section. `tw.Compact` has a `Merge` state that enables
compact width calculation for merged cells. `tw.Struct` has `AutoHeader`
(whether headers are extracted from struct fields when `Bulk` receives a
slice of structs - on by default) and `Tags`, the priority-ordered list of
struct tag keys checked for header names, defaulting to `["json", "db"]`.

States use the `tw.State` type: `tw.On` enables a feature, `tw.Off`
disables it, and `tw.Unknown` leaves the default in place. `State` has
`Enabled()`, `Disabled()`, `Default()`, `Toggle()`, `Cond()`, and `Or()`
helpers.

### The With* options

Functional options are the quickest way to configure a table at creation.
They fall into groups:

**Sections** - one option per setting, per section. The header, row, and
footer variants share the same suffixes:

| Option | What it sets |
|---|---|
| `WithHeader(headers []string)` / `WithFooter(footers []string)` | Section content |
| `WithHeaderAlignment` / `WithRowAlignment` / `WithFooterAlignment` | `tw.Align` for the section |
| `WithHeaderAlignmentConfig` / `WithRowAlignmentConfig` / `WithFooterAlignmentConfig` | Full `tw.CellAlignment` |
| `WithHeaderAutoFormat` / `WithRowAutoFormat` / `WithFooterAutoFormat` | `tw.State` for title-casing |
| `WithHeaderAutoWrap` / `WithRowAutoWrap` / `WithFooterAutoWrap` | Wrap mode (`tw.Wrap*`) |
| `WithHeaderConfig` / `WithRowConfig` / `WithFooterConfig` | Whole `tw.CellConfig` |
| `WithHeaderControl` / `WithFooterControl` | `tw.Control` (hide the section) |
| `WithHeaderFilter` / `WithRowFilter` / `WithFooterFilter` | `tw.CellFilter` |
| `WithHeaderCallbacks` / `WithRowCallbacks` / `WithFooterCallbacks` | `tw.CellCallbacks` |
| `WithHeaderMaxWidth` / `WithRowMaxWidth` / `WithFooterMaxWidth` | Section max width |
| `WithHeaderMergeMode` / `WithRowMergeMode` / `WithFooterMergeMode` | Merge mode |
| `WithHeaderPaddingPerColumn` / `WithRowPaddingPerColumn` / `WithFooterPaddingPerColumn` | `[]tw.Padding` |

**Table-wide:**

| Option | What it sets |
|---|---|
| `WithConfig(cfg Config)` | Whole `Config` at once |
| `WithRenderer(f tw.Renderer)` | The renderer |
| `WithRendererSettings(settings tw.Settings)` | Separator and line visibility |
| `WithRendition(rendition tw.Rendition)` | Borders, symbols, settings |
| `WithBorders(borders tw.Border)` | Border visibility (kept for compatibility; prefer `WithRendition`) |
| `WithSymbols(symbols tw.Symbols)` | Border symbols (kept for compatibility; prefer `WithRendition`) |
| `WithAlignment(alignment tw.Alignment)` | Alignment builder value |
| `WithBehavior(behavior tw.Behavior)` | Whole `Behavior` |
| `WithAutoHide(state tw.State)` | Hide empty columns |
| `WithTrimSpace` / `WithTrimLine` / `WithTrimTab` | Trimming states |
| `WithEastAsian(state tw.State)` | East Asian wide-character handling |
| `WithCondition(cond *runewidth.Condition)` | Custom width condition |
| `WithDebug(debug bool)` | Debug logging |
| `WithLogger(logger *ll.Logger)` | Custom logger |
| `WithMaxWidth(width int)` | Total table width cap |
| `WithTableMax(width int)` | Same cap, table-level |
| `WithColumnMax(width int)` | Per-column max width |
| `WithColumnWidths(widths tw.Mapper[int, int])` | Fixed column widths |
| `WithWidths(width tw.CellWidth)` | `CellWidth` for the table |
| `WithPadding(padding tw.Padding)` | Global cell padding |
| `WithCounters(counters ...tw.Counter)` | Line counters |
| `WithLineCounter()` | Attach a line counter |
| `WithStreaming(c tw.StreamConfig)` | Enable streaming mode |
| `WithStringer(stringer interface{})` | Custom struct-to-row function |
| `WithStringerCache()` | Cache stringer results |
| `WithStringerCacheCustom(cache twcache.Cache[reflect.Type, reflect.Value])` | Custom stringer cache |

### Configure after creation

`Table.Configure` adjusts the live config with a function. It is handy for
tweaks that depend on data you only learn after creating the table:

```go
table, err := tablewriter.NewCSV(os.Stdout, "test.csv", true)
if err != nil {
	log.Fatalf("Error: %v", err)
}

table.Configure(func(config *tablewriter.Config) {
	config.Row.Alignment.Global = tw.AlignLeft
})
table.Render()
```

`Table.Config()` returns a copy of the current config for inspection, and
`Table.Options(opts ...Option)` applies more options to an existing table.

### ConfigBuilder: the fluent way

`NewConfigBuilder` builds a `Config` through chained builders - one per
section, plus behavior and per-column builders. Each section builder ends
with `Build()`, which returns the parent builder, so you can keep chaining
until the final `Build()` returns the `Config`:

```go
b := tablewriter.NewConfigBuilder()
b.Row().Merging().
	WithMode(tw.MergeVertical).
	ByColumnIndex([]int{0, 3}).
	Build()

table := tablewriter.NewTable(&buf,
	tablewriter.WithConfig(b.Build()),
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{
			Separators: tw.Separators{BetweenRows: tw.On},
		},
	})),
)
```

The section builders are `Header()`, `Row()`, and `Footer()`, each exposing
`Alignment()`, `Callbacks()`, `Filter()`, `Formatting()`, `Merging()`, and
`Padding()` sub-builders. The alignment builder offers `WithGlobal` and
`WithPerColumn`; the formatting builder offers `WithAutoFormat`,
`WithAutoWrap`, and `WithMergeMode`; the merging builder offers `WithMode`
and `ByColumnIndex`; the padding builder offers `WithGlobal`,
`WithPerColumn`, and `AddColumnPadding`; the callbacks builder offers
`WithGlobal`, `WithPerColumn`, and `AddColumnCallback`; the filter builder
offers `WithGlobal`, `WithPerColumn`, and `AddColumnFilter`.

`Behavior()` returns a behavior builder with `WithAutoHeader`,
`WithAutoHide`, `WithCompactMerge`, `WithFooterHide`, `WithHeaderHide`,
`WithTrimSpace`, and `WithTrimTab`. `ForColumn(col)` returns a column
builder with `WithAlignment` and `WithMaxWidth`. The root builder also has
direct `With*` methods for common settings: `WithMaxWidth`,
`WithHeaderAlignment`, `WithRowAlignment`, `WithFooterAlignment`,
`WithHeaderAutoFormat`, `WithRowAutoFormat`, `WithFooterAutoFormat`,
`WithHeaderAutoWrap`, `WithRowAutoWrap`, `WithFooterAutoWrap`,
`WithHeaderGlobalPadding`, `WithRowGlobalPadding`,
`WithFooterGlobalPadding`, `WithHeaderMaxWidth`, `WithRowMaxWidth`,
`WithFooterMaxWidth`, `WithHeaderMergeMode`, `WithRowMergeMode`,
`WithFooterMergeMode`, `WithAutoHide`, `WithDebug`, `WithTrimSpace`, and
`WithTrimTab`.

Use `ConfigBuilder` when a table has several interacting settings - the
chain reads like the table it produces. Use a `Config` literal when the
configuration is fixed and shared, and `With*` options for one-off tweaks.

## Rendering

Rendering is the moment a table turns its data and configuration into
output. This page covers the lifecycle - creating, filling, and rendering a
table - plus streaming mode, captions, and what you can do after a render.

### The lifecycle

A table goes through four stages:

```go
// 1. Create - pick a writer and any options.
table := tablewriter.NewTable(os.Stdout)

// 2. Configure - optional; see Configuration.
table.Configure(func(config *tablewriter.Config) {
	config.Row.Alignment.Global = tw.AlignLeft
})

// 3. Add data - header, rows, footer, in any order.
table.Header("Name", "Age", "City")
table.Append([]string{"Alice", "25", "New York"})
table.Bulk(data)
table.Footer([]string{"", "Total", "2"})

// 4. Render - writes everything to the writer.
if err := table.Render(); err != nil {
	log.Fatal(err)
}
```

`Render()` returns an `error`. Check it: rendering can fail if the writer
fails, if the configuration is inconsistent, or if a custom renderer
reports a problem. In v1, `Append` and `Bulk` also return errors - handle
them the same way instead of ignoring them.

### Constructors

- `NewTable(w io.Writer, opts ...Option) *Table` - the main constructor.
  Pass `With*` options to configure the table as you create it. The
  default renderer is Blueprint (Unicode borders).

Tables write to any `io.Writer`: `os.Stdout`, a file, a `bytes.Buffer`, or a
network connection.

### Adding data

| Method | What it does |
|---|---|
| `Header(elements ...any)` | Sets the header row. Accepts variadic values or a single slice. |
| `Footer(elements ...any)` | Sets the footer row. Same calling conventions as `Header`. |
| `Append(rows ...interface{}) error` | Adds one row per argument. Each row can be a slice, a struct, or variadic values. |
| `Bulk(rows interface{}) error` | Adds many rows at once from a slice of rows or a slice of structs. |
| `Reset()` | Clears all data and state so the table can be reused. |
| `Lines() int` | Reports how many lines the last render produced. |
| `Counters() []tw.Counter` | Returns the attached line counters. |
| `Debug() *bytes.Buffer` | Returns the buffered debug log (only when `Debug` is on). |
| `Trimmer(str string) string` | Applies the table's trimming rules to a string. |
| `Config() Config` | Returns a copy of the current configuration. |
| `Configure(fn func(cfg *Config)) *Table` | Mutates the live configuration. |
| `Options(opts ...Option) *Table` | Applies more options to an existing table. |
| `Renderer() tw.Renderer` | Returns the active renderer. |
| `Logger() *ll.Logger` | Returns the table's logger. |

Rows accept more than strings. Any value with a `String()` method renders
through it, and a value with a `Format()` method uses `Format()` instead.
Structs are expanded field by field - see [Data Input](#data-input) for
the full rules, including `tw` struct tags.

### Captions

`Caption` attaches a caption to the table. Build it with the fluent
`tw.Caption` methods:

```go
table.Caption(tw.Caption{}.WithText("Monthly sales by region").WithSpot(tw.SpotTopCenter))
```

`Caption.WithText` sets the text, `WithAlign` sets its alignment,
`WithSpot` sets its placement, and `WithWidth` caps its width. Captions
render outside the table frame, above or below it depending on the spot.

### Streaming

Streaming renders rows as they arrive instead of waiting for the full
dataset. Enable it with `WithStreaming`, then drive the table with
`Start`, `Append`, and `Close`:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
)

if err := table.Start(); err != nil {
	log.Fatalf("Start failed: %v", err)
}
defer table.Close()

table.Header([]string{"ID", "Description", "Status"})

for _, row := range data {
	table.Append(row)
	time.Sleep(500 * time.Millisecond) // simulate a live feed
}

table.Footer([]string{"", "Total", "3"})
```

The header prints as soon as `Header` is called, each row prints as it is
appended, and the footer and bottom border print when `Close` runs. The
output appears incrementally, which is what makes streaming right for
progress displays, log tails, and long-running jobs.

`tw.StreamConfig` has three fields:

- `Enable` - turns streaming on.
- `StrictColumns` - when true, `Append` returns an error if a row's cell
  count does not match the established column count. When false (the
  default), mismatched rows are padded or truncated with a warning log.
- `Widths` - a `tw.CellWidth` for streaming width control. Deprecated in
  favor of top-level `Config.Widths`, but still respected when
  `Config.Widths` is not set.

Two behaviors differ in streaming mode: auto-hiding empty columns is
ignored (the renderer cannot know a column is empty until the stream
ends), and trimming rules that need the whole cell are limited. The
Ocean renderer is built for this mode - see [Renderers](#renderers).

### Nested tables

Because a table writes to any `io.Writer`, you can render a small table
into a `bytes.Buffer` and use the result as a cell in a bigger table:

```go
createSubTable := func(s string) string {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Borders: tw.BorderNone,
			Symbols: tw.NewSymbols(tw.StyleASCII),
			Settings: tw.Settings{
				Separators: tw.Separators{BetweenRows: tw.On},
				Lines:      tw.Lines{ShowFooterLine: tw.On},
			},
		})),
		tablewriter.WithConfig(tablewriter.Config{
			MaxWidth: 10,
			Row:      tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		}),
	)
	table.Append([]string{s, s})
	table.Append([]string{s, s})
	table.Render()
	return buf.String()
}

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Borders:  tw.BorderNone,
		Settings: tw.Settings{Separators: tw.Separators{BetweenColumns: tw.On}},
	})),
	tablewriter.WithConfig(tablewriter.Config{
		MaxWidth: 30,
		Row:      tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
	}),
)
table.Append([]string{createSubTable("A"), createSubTable("B")})
table.Append([]string{createSubTable("C"), createSubTable("D")})
table.Render()
```

```
  A | A  │  B | B
 ---+--- │ ---+---
  A | A  │  B | B
  C | C  │  D | D
 ---+--- │ ---+---
  C | C  │  D | D
```

### Reusing a table

`Reset()` clears headers, rows, footers, and render state. The
configuration and renderer stay in place, so you can refill the same table
with a new dataset and call `Render()` again. This is useful for periodic
reports that share one layout.

### Errors and debugging

Turn on `Debug` (via `WithDebug(true)` or `Config.Debug`) to record what
the renderer does. `Table.Debug()` returns the log as a `*bytes.Buffer`.
The log is most useful when a table renders empty, columns come out the
wrong width, or a renderer reports an error - it shows the configuration
the renderer actually saw, which is often not the configuration you thought
you set.

## Data Input

TableWriter accepts data in several shapes. The shape you choose depends
on where the data lives: in your code, in a struct, in a CSV file, or
arriving over time. This page covers each one.

### Slices

The most common input is a slice of rows. Rows can be slices of strings or
slices of `any`, and `Header`, `Append`, and `Bulk` all accept them:

```go
data := [][]string{
	{"Alice", "25", "New York"},
	{"Bob", "30", "Boston"},
}

table := tablewriter.NewTable(os.Stdout)
table.Header([]string{"Name", "Age", "City"})
table.Bulk(data)
table.Render()
```

`Append` adds one row at a time and `Bulk` adds many. Both return an
`error`. Mixing them is fine - bulk-add a batch, then append rows as they
arrive.

Values are not limited to strings. `Append` and `Bulk` accept
`[][]any`, and each value renders through its `String()` method when it
has one. A value with a `Format()` method uses `Format()` instead -
`Format()` wins when both exist. This is how the `Age` type in the
Quickstart prints `25 yrs` instead of `25`.

### Structs

Pass a struct to `Append`, or a slice of structs to `Bulk`, and
TableWriter expands each field into a column:

```go
type Employee struct {
	ID         int
	Name       string
	Age        int
	Department string
	Salary     float64
}

func employeeStringer(e interface{}) []string {
	emp, ok := e.(Employee)
	if !ok {
		return []string{"Error: Invalid type"}
	}
	return []string{
		fmt.Sprintf("%d", emp.ID),
		emp.Name,
		fmt.Sprintf("%d", emp.Age),
		emp.Department,
		fmt.Sprintf("%.2f", emp.Salary),
	}
}

employees := []Employee{
	{ID: 1, Name: "Alice Smith", Age: 28, Department: "Engineering", Salary: 75000.50},
	{ID: 2, Name: "Bob Johnson", Age: 34, Department: "Marketing", Salary: 62000.00},
}

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Symbols: tw.NewSymbols(tw.StyleRounded),
	})),
	tablewriter.WithStringer(employeeStringer),
	tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{
			Formatting: tw.CellFormatting{AutoFormat: tw.On},
			Alignment:  tw.CellAlignment{Global: tw.AlignCenter},
		},
		Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
		Footer: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignRight}},
	}),
)
table.Header([]string{"ID", "Name", "Age", "Department", "Salary"})

for _, emp := range employees {
	table.Append(emp)
}
table.Render()
```

#### How struct fields become columns

When you `Bulk` a slice of structs, TableWriter reflects over the struct
type: each exported field becomes a column, in declaration order. Embedded
structs are expanded inline, and nil embedded pointers are replaced with
zero structs so the schema stays stable. Headers come from the field names
unless `Behavior.Structs.AutoHeader` is off, and the header names are taken
from struct tags first - the `Tags` list (default `["json", "db"]`) is
checked in order, and the first tag found on a field wins. Unexported
fields and `json:"-"` fields are skipped.

#### The tw struct tag

Fields can carry a `tw` tag that controls how the column renders. The
recognized keys are:

| Key | Purpose | Example |
|---|---|---|
| `name` | Override the column header | `` tw:"name=Full Name" `` |
| `align` | Column alignment (`left`, `right`, `center`) | `` tw:"align=right" `` |
| `header_align` | Header alignment for this column | `` tw:"header_align=center" `` |
| `max_width` | Maximum width for the column | `` tw:"max_width=20" `` |
| `pad_left` / `pad_right` | Padding characters | `` tw:"pad_left= " `` |
| `trim_space` | Trim spaces in this column | `` tw:"trim_space=true" `` |
| `trim_tab` | Trim tabs in this column | `` tw:"trim_tab=true" `` |
| `auto_format` | Title-case the header | `` tw:"auto_format=true" `` |
| `wrap` | Wrap mode for the column | `` tw:"wrap=truncate" `` |
| `-` | Skip the field entirely | `` tw:"-" `` |

```go
type Product struct {
	Name  string  `tw:"name=Product,align=left"`
	Price float64 `tw:"name=Price,align=right,max_width=12"`
	Stock int     `tw:"-"`
}
```

#### Custom stringers

`WithStringer` takes a function that converts one value into a row of
strings. It is the escape hatch for types whose default rendering is not
what you want - database rows, types from another package, or values that
need formatting logic:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithStringer(employeeStringer),
)
```

`WithStringerCache()` caches stringer results so repeated values are only
converted once. `WithStringerCacheCustom` takes a custom cache - a
`twcache.Cache[reflect.Type, reflect.Value]` built with `twcache.NewLRU`
or `twcache.NewLRUEvict`. Caching pays off when the same values appear in
many rows; skip it when rows are unique.

### CSV files

`NewCSV` builds a table directly from a CSV file, and `NewCSVReader` does
the same from an `encoding/csv.Reader` you already configured:

```go
table, err := tablewriter.NewCSV(os.Stdout, "test.csv", true)
if err != nil {
	log.Fatalf("Error: %v", err)
}

table.Configure(func(config *tablewriter.Config) {
	config.Row.Alignment.Global = tw.AlignLeft
})
table.Render()
```

The arguments are the writer, the file name (or reader), and `hasHeader` -
pass `true` when the first CSV row is a header. Both constructors accept
the same `With*` options as `NewTable`, so the CSV table is configured
exactly like any other table.

A CSV reader gives you control over the input before TableWriter sees it -
custom delimiters, comment characters, lazy quotes, and ragged rows are all
`encoding/csv.Reader` settings. Build the reader, then hand it over:

```go
f, _ := os.Open("data.csv")
defer f.Close()

r := csv.NewReader(f)
r.Comma = ';'
r.FieldsPerRecord = -1

table, err := tablewriter.NewCSVReader(os.Stdout, r, true)
if err != nil {
	log.Fatal(err)
}
table.Render()
```

### Streaming input

When rows arrive over time, enable streaming and append as they come - the
table prints each row as it arrives instead of buffering everything:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
)

if err := table.Start(); err != nil {
	log.Fatalf("Start failed: %v", err)
}
defer table.Close()

table.Header([]string{"ID", "Description", "Status"})
for _, row := range data {
	table.Append(row)
	time.Sleep(500 * time.Millisecond)
}
table.Footer([]string{"", "Total", "3"})
```

`tw.StreamConfig.StrictColumns` makes `Append` return an error when a row
has the wrong number of cells; with it off (the default), short rows are
padded and long rows truncated, with a warning log. Streaming pairs with
the Ocean renderer. See [Rendering](#rendering) for the full lifecycle.

### Database rows

TableWriter is database-friendly: `sql.Null*` values render natively from
structs, and a query result maps naturally onto `Append` in a loop:

```go
rows, err := db.Query("SELECT name, age, city FROM users")
if err != nil {
	log.Fatal(err)
}
defer rows.Close()

table := tablewriter.NewTable(os.Stdout)
table.Header("Name", "Age", "City")
for rows.Next() {
	var name, city string
	var age int
	if err := rows.Scan(&name, &age, &city); err != nil {
		log.Fatal(err)
	}
	table.Append([]string{name, fmt.Sprint(age), city})
}
table.Render()
```

For repeated queries, define a struct for the row shape and use
`WithStringer` once instead of formatting every row by hand.

## Renderers

A renderer turns a configured table into output. You pick one with
`WithRenderer` when you create the table; everything else - data,
configuration, sections - stays the same. The default renderer is
Blueprint, which draws Unicode tables.

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewMarkdown()),
)
```

### The Renderer interface

All renderers implement `tw.Renderer`:

```go
type Renderer interface {
	Start(w io.Writer) error
	Header(headers [][]string, ctx Formatting)
	Row(row []string, ctx Formatting)
	Footer(footers [][]string, ctx Formatting)
	Line(ctx Formatting)
	Config() Rendition
	Close() error
	Logger(logger *ll.Logger)
}
```

`Start` and `Close` bracket a render (streaming renderers use them to emit
the opening and closing frame). `Header`, `Row`, and `Footer` emit one
section each, `Line` emits a separator, and `Config` returns the
`tw.Rendition` the renderer is using. If you need an output format that
does not ship with the library, implement this interface and pass your
renderer to `WithRenderer`. `Formatting`, `RowContext`, and `CellContext`
carry everything a custom renderer needs: the row's cells, their
alignments, widths, padding, and merge state.

### Rendition: how a renderer looks

`tw.Rendition` is the visual styling a renderer applies:

```go
type Rendition struct {
	Borders   Border   // outer frame visibility
	Symbols   Symbols  // border and junction characters
	Settings  Settings // separators and lines
	Streaming bool
}
```

`tw.Border` toggles each side of the outer frame (`Left`, `Right`, `Top`,
`Bottom`) and has an `Overwrite` flag. `tw.Settings` holds `Separators`
(`ShowHeader`, `ShowFooter`, `BetweenRows`, `BetweenColumns`) and `Lines`
(`ShowTop`, `ShowBottom`, `ShowHeaderLine`, `ShowFooterLine`), plus a
`CompactMode` state reserved for future use. Every field is a `tw.State`:
`tw.On`, `tw.Off`, or `tw.Unknown` for the default.

`tw.Symbols` is the set of characters used to draw the table. Build one
with `tw.NewSymbols(style)` - the styles are `tw.StyleASCII`,
`tw.StyleLight`, `tw.StyleHeavy`, `tw.StyleDouble`,
`tw.StyleDoubleLong`, `tw.StyleLightHeavy`, `tw.StyleHeavyLight`,
`tw.StyleLightDouble`, `tw.StyleDoubleLight`, `tw.StyleRounded`,
`tw.StyleMarkdown`, `tw.StyleGraphical`, `tw.StyleMerger`,
`tw.StyleDotted`, `tw.StyleArrow`, `tw.StyleStarry`, `tw.StyleHearts`,
`tw.StyleCircuit`, `tw.StyleNature`, `tw.StyleArtistic`, `tw.Style8Bit`,
`tw.StyleChaos`, `tw.StyleDots`, `tw.StyleBlocks`, `tw.StyleZen`,
`tw.StyleVintage`, `tw.StyleSketch`, `tw.StyleArrowDouble`,
`tw.StyleCelestial`, `tw.StyleCyber`, `tw.StyleRunic`,
`tw.StyleIndustrial`, `tw.StyleInk`, `tw.StyleArcade`, `tw.StyleBlossom`,
`tw.StyleDefault`, `tw.StyleFrosted`, `tw.StyleMosaic`, `tw.StyleUFO`,
`tw.StyleSteampunk`, `tw.StyleGalaxy`, `tw.StyleJazz`, `tw.StylePuzzle`,
`tw.StyleHypno`, and `tw.StyleNone`.

For full control, build a custom set with `tw.NewSymbolCustom(name)` and
its `With*` methods:

```go
symbols := tw.NewSymbolCustom("Nature").
	WithRow("~").
	WithColumn("|").
	WithTopLeft("🌱").
	WithTopMid("🌿").
	WithTopRight("🌱").
	WithMidLeft("🍃").
	WithCenter("❀").
	WithMidRight("🍃").
	WithBottomLeft("🌻").
	WithBottomMid("🌾").
	WithBottomRight("🌻")

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{Symbols: symbols})),
)
```

Pass a `Rendition` to `WithRendition` to change the look without swapping
the renderer, or to `renderer.NewBlueprint` / `renderer.NewMarkdown`
directly.

### Blueprint (default)

`renderer.NewBlueprint(configs ...tw.Rendition) *Blueprint` draws the
classic Unicode table - the output you saw on the Quickstart page. It is
the default when you do not pass a renderer, and the right choice for
terminal output. Pass a `Rendition` to change its borders, symbols, and
separator lines:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Borders: tw.BorderNone,
		Symbols: tw.NewSymbols(tw.StyleASCII),
		Settings: tw.Settings{
			Separators: tw.Separators{BetweenRows: tw.On},
			Lines:      tw.Lines{ShowFooterLine: tw.On},
		},
	})),
)
```

With `StyleASCII` the same table renders with `+`, `-`, and `|` instead of
Unicode box-drawing characters - useful when the output may pass through
an ASCII-only channel.

### Markdown

`renderer.NewMarkdown(configs ...tw.Rendition) *Markdown` renders a
GitHub-flavored Markdown table, ready to paste into documentation:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewMarkdown()),
)
table.Header([]string{"Name", "Age", "City"})
table.Bulk(data)
table.Render()
```

```
|    NAME    |  AGE   |   CITY   |
|:-----------|:-------|:---------|
| Alice Mask | 25 yrs | New York |
| Bob Marley | 30 yrs | Boston   |
```

Alignment markers in the separator row follow the column alignment, and
cell content is escaped so Markdown-significant characters do not break
the table. Use it for generated docs, README snippets, and issue reports.

### HTML

`renderer.NewHTML(configs ...HTMLConfig) *HTML` renders a `<table>` element
with per-section CSS classes and optional content escaping:

```go
htmlCfg := renderer.HTMLConfig{
	TableClass:     "sales-table",
	HeaderClass:    "table-header",
	BodyClass:      "table-body",
	FooterClass:    "table-footer",
	RowClass:       "table-row",
	HeaderRowClass: "header-row",
	FooterRowClass: "footer-row",
	EscapeContent:  true,
}

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewHTML(htmlCfg)),
)
```

`HTMLConfig` fields:

| Field | Purpose |
|---|---|
| `EscapeContent` | Escape HTML characters in cell content (`&` becomes `&amp;`) |
| `AddLinesTag` | Wrap multiline content in `<lines>` tags |
| `TableClass` | CSS class for `<table>` |
| `HeaderClass` | CSS class for `<thead>` |
| `BodyClass` | CSS class for `<tbody>` |
| `FooterClass` | CSS class for `<tfoot>` |
| `RowClass` | CSS class for `<tr>` in the body |
| `HeaderRowClass` | CSS class for `<tr>` in the header |
| `FooterRowClass` | CSS class for `<tr>` in the footer |

Merged cells become `colspan` attributes, and alignment becomes an inline
`text-align` style. Keep `EscapeContent` on when cell data comes from users
or external input - it is the default-safe choice.

### SVG

`renderer.NewSVG(configs ...SVGConfig) *SVG` renders the table as a
standalone SVG document: rectangles for cells, text elements for content,
and lines for borders. Write it to a file and it opens in any browser or
image viewer:

```go
file, err := os.OpenFile("out.svg", os.O_CREATE|os.O_WRONLY, 0644)
if err != nil {
	ll.Fatal(err)
}
defer file.Close()

table := tablewriter.NewTable(file, tablewriter.WithRenderer(renderer.NewSVG()))
table.Header("Name", "Age", "City")
table.Bulk(data)
table.Render()
```

`SVGConfig` fields:

| Field | Purpose |
|---|---|
| `FontFamily` | Font family, e.g. `"Arial, sans-serif"` |
| `FontSize` | Base font size in SVG units |
| `LineHeightFactor` | Line-height multiplier, e.g. `1.2` |
| `Padding` | Padding inside cells |
| `StrokeWidth` | Line width for borders |
| `StrokeColor` | Stroke color, e.g. `"black"` |
| `HeaderBG` | Header background color |
| `RowBG` | Row background color |
| `RowAltBG` | Alternating row background color |
| `FooterBG` | Footer background color |
| `Debug` | Enable debug output |

Use SVG when a table needs to be an image - embedded in a report, a slide,
or a page that cannot run the library.

### Colorized

`renderer.NewColorized(configs ...ColorizedConfig) *Colorized` renders
ANSI-colored ASCII tables for terminals. Colors are set per section with
`renderer.Tint` values:

```go
colorCfg := renderer.ColorizedConfig{
	Header: renderer.Tint{
		FG: renderer.Colors{color.FgGreen, color.Bold},
		BG: renderer.Colors{color.BgHiWhite},
	},
	Column: renderer.Tint{
		FG: renderer.Colors{color.FgCyan},
		Columns: []renderer.Tint{
			{FG: renderer.Colors{color.FgMagenta}},
			{},
			{FG: renderer.Colors{color.FgHiRed}},
		},
	},
	Footer: renderer.Tint{
		FG: renderer.Colors{color.FgYellow, color.Bold},
	},
	Border:    renderer.Tint{FG: renderer.Colors{color.FgWhite}},
	Separator: renderer.Tint{FG: renderer.Colors{color.FgWhite}},
}

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewColorized(colorCfg)),
)
```

`ColorizedConfig` fields: `Borders` (`tw.Border`), `Settings`
(`tw.Settings`), `Header`, `Column`, `Footer`, `Border`, and `Separator`
(all `renderer.Tint`), and `Symbols` (`tw.Symbols`).

A `Tint` has `FG` and `BG` (`renderer.Colors`) plus a `Columns` slice of
per-column `Tint` overrides - an empty entry inherits the section default.
`Tint.Apply(text)` returns the text wrapped in its color codes, unchanged
when no colors are set.

#### 24-bit color

Besides the named `color.Fg*` / `color.Bg*` attributes from
`github.com/fatih/color`, tints accept 24-bit true color. `renderer.RGB`
and `renderer.BgRGB` take red, green, and blue channels (0–255; out-of-range
values are clamped), while `renderer.Hex` and `renderer.BgHex` parse a
`#RRGGBB` or `#RGB` string, with or without the leading `#`. All of them
return a `renderer.Colors`, so they slot in wherever named attributes do:

```go
orange, _ := renderer.Hex("#ff8800")

colorCfg := renderer.ColorizedConfig{
	Header: renderer.Tint{
		FG: append(orange, color.Bold),
		BG: renderer.BgRGB(30, 30, 30),
	},
	Column: renderer.Tint{FG: renderer.RGB(0, 200, 180)},
}
```

Terminals without true-color support may approximate or ignore these
colors.

### Ocean (streaming)

`renderer.NewOcean(oceanConfig ...OceanConfig) *Ocean` is the streaming
renderer: it writes rows as they arrive and keeps column widths stable
while the stream is open. Pair it with `WithStreaming`:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewOcean()),
	tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
)
table.Start()
table.Header([]string{"ID", "Description", "Status"})
table.Append([]string{"1", "Short desc", "DONE"})
table.Close()
```

`OceanConfig` is currently an empty struct - the renderer takes no
configuration beyond the table's own `Config`. Use Ocean whenever output
is produced incrementally: progress displays, live feeds, and long-running
jobs. See [Rendering](#rendering) for the streaming lifecycle.

### Junction (color helper)

`renderer.NewJunction(ctx JunctionContext) *Junction` renders the junction
points of a table - corners and intersections - with color support. It is
a helper used by the colorized rendering path, not a standalone table
renderer: you do not pass it to `WithRenderer`. `JunctionContext` carries
the `Symbols`, the current `tw.Formatting`, the column index, a logger,
and the `BorderTint` and `SeparatorTint` to apply. Its `GetSegment`
method decides, from the merge state of the current and next rows, whether
a junction renders as a colored line or as empty space. You only need it
if you are building a custom colored renderer and want its junctions to
match the rest of the table.

### Choosing a renderer

| Need | Renderer |
|---|---|
| Terminal output, default look | Blueprint |
| ASCII-only output | Blueprint with `tw.StyleASCII` |
| Documentation or README snippets | Markdown |
| Web pages, styled with CSS | HTML |
| Tables as images | SVG |
| Colored terminal output | Colorized |
| Rows arriving over time | Ocean |
| A format that does not exist yet | Implement `tw.Renderer` |

## Width and Truncation

Column widths decide whether a table is readable. TableWriter computes
them from content by default, lets you cap or fix them, wraps or truncates
text that does not fit, and measures widths correctly for wide characters,
tabs, and ANSI color codes. This page covers all of it, plus the cell
merging that interacts with widths.

### How widths are computed

By default, each column is as wide as its widest cell, plus padding.
Nothing else to do - the table sizes itself. When content is long, the
table grows; when you need it to stop growing, the knobs below take over.

`tw.CellWidth` is the shared width type:

```go
type CellWidth struct {
	Global    int
	PerColumn Mapper[int, int]
}
```

`CellWidth.Constrained()` reports whether any limit is set.

### Capping the table

`Config.MaxWidth` caps the total table width in characters. Set it with
`WithMaxWidth` or `WithTableMax`:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithMaxWidth(80),
)
```

When the cap binds, columns shrink and long cells wrap or truncate
according to their `AutoWrap` mode. `Config.Widths` (set with
`WithWidths`) fixes widths table-wide instead of capping the total:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithConfig(tablewriter.Config{
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int](),
		},
	}),
)
```

### Per-column widths

`WithColumnWidths` takes a `tw.Mapper[int, int]` of column index to width,
and `WithColumnMax` sets one maximum for every column:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithColumnWidths(tw.NewMapper[int, int]().Set(0, 20).Set(2, 12)),
	tablewriter.WithColumnMax(30),
)
```

Per-section caps live on `CellConfig` as `ColMaxWidths` - the header, row,
and footer sections can each have different limits:

```go
Row: tw.CellConfig{
	ColMaxWidths: tw.CellWidth{Global: 25},
}
```

The `ConfigBuilder` exposes the same settings as `WithMaxWidth`,
`WithHeaderMaxWidth`, `WithRowMaxWidth`, `WithFooterMaxWidth`, and
`ForColumn(col).WithMaxWidth(width)`.

### Wrapping and truncation

`CellFormatting.AutoWrap` decides what happens when text is wider than its
column. The modes are `tw.WrapNormal` (word wrap), `tw.WrapTruncate`
(cut with an ellipsis), `tw.WrapBreak` (break words to fit), and
`tw.WrapNone`:

```go
table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewColorized(colorCfg)),
	tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
			Alignment:    tw.CellAlignment{Global: tw.AlignLeft},
			ColMaxWidths: tw.CellWidth{Global: 25},
		},
	}),
)
```

With `WrapNormal`, a long description flows onto continuation lines inside
its cell. With `WrapTruncate`, it is cut and ends with `…`. The per-section
options `WithHeaderAutoWrap`, `WithRowAutoWrap`, and
`WithFooterAutoWrap` set the mode for one section, and the `tw` struct tag
`wrap` sets it for a single column.

In streaming mode, truncation is the norm: the Ocean renderer cuts long
cells with `…` because it cannot reflow rows it has already printed. See
[Rendering](#rendering).

### Measuring width: the twwidth package

The `pkg/twwidth` package measures display width - the number of terminal
columns a string occupies - which is not the same as its byte or rune
length once wide characters, tabs, and ANSI escapes are involved:

- `twwidth.Width(str string) int` - cached display width.
- `twwidth.WidthNoCache(str string) int` - the same measurement without
  the cache.
- `twwidth.WidthWithOptions(str string, opts Options) int` - measured with
  explicit options.
- `twwidth.Display(cond *runewidth.Condition, str string) int` - width
  under a given `runewidth` condition.
- `twwidth.Truncate(s string, maxWidth int, suffix ...string) string` -
  cut a string to a display width, appending the suffix (typically `…`)
  inside the budget. Returns `""` for a negative width and the original
  string when it already fits.
- `twwidth.Filter() *regexp.Regexp` - the expression used to strip ANSI
  sequences before measuring.

Width results are cached; `twwidth.GetCacheStats()` reports the cache size,
capacity, and hit rate, and `twwidth.SetCacheCapacity(capacity int)` tunes
it.

#### East Asian wide characters

CJK characters occupy two terminal columns. `twwidth` detects the
environment and adjusts:

- `twwidth.IsEastAsian() bool` and `twwidth.EastAsianMode() string` report
  the current detection.
- `twwidth.EastAsianDetect() bool` and
  `twwidth.EastAsianConservative() bool` report the detection details.
- `twwidth.SetEastAsian(enable bool)` forces wide-character handling on or
  off, and `twwidth.EastAsianForceLegacy(force bool)` forces the legacy
  behavior.
- `twwidth.SetForceNarrow(enable bool)` forces box-drawing characters to
  count as narrow regardless of the East Asian setting.
- `twwidth.SetOptions(opts Options)` sets both knobs at once through
  `twwidth.Options{EastAsianWidth, ForceNarrowBorders}`.
- `twwidth.Debugging() Detection` reports the detection state, and
  `twwidth.SetCondition(cond *runewidth.Condition)` installs a custom
  width condition (the same condition `WithCondition` passes to a table).

Enable East Asian handling on a table with `WithEastAsian(tw.On)`.

#### Tabs

`twwidth.SetTabWidth(w int)` and `twwidth.TabWidth()` control how wide a
tab counts; `twwidth.IsTab(r rune) bool` tests a rune, and
`twwidth.TabInstance() *Tabinal` returns the shared tab handler.
`WithTrimTab(tw.On)` trims tabs from cell edges at the table level.

### Cell merging

Merging joins identical adjacent cells so repeated values print once,
spanning the rows or columns they cover. The mode lives on
`tw.CellMerging.Mode`:

- `tw.MergeNone` - no merging.
- `tw.MergeVertical` - merge identical values down a column.
- `tw.MergeHorizontal` - merge identical values across a row.
- `tw.MergeBoth` - both directions.
- `tw.MergeHierarchical` - tree-style merging for nested data: a value
  spans the rows of every distinct value beneath it.

`CellMerging.ByColumnIndex` (a `Mapper[int, bool]`) restricts merging to
specific columns; `ByRowIndex` is reserved for future use. The per-section
options are `WithHeaderMergeMode`, `WithRowMergeMode`, and
`WithFooterMergeMode`, and the builder form is `Row().Merging().WithMode(...).ByColumnIndex([]int{...})`.

Hierarchical merging turns flat rows into a visible tree:

```go
data := [][]string{
	{"Engineering", "Backend", "API Team", "Alice"},
	{"Engineering", "Backend", "Database Team", "Bob"},
	{"Engineering", "Frontend", "UI Team", "Charlie"},
	{"Marketing", "Digital", "SEO Team", "Dave"},
	{"Marketing", "Digital", "Content Team", "Eve"},
}

table := tablewriter.NewTable(os.Stdout,
	tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
	})),
	tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		Row: tw.CellConfig{
			Merging:   tw.CellMerging{Mode: tw.MergeHierarchical},
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
		},
	}),
)
table.Header([]string{"Department", "Division", "Team", "Lead"})
table.Bulk(data)
table.Render()
```

```
┌─────────────┬──────────┬───────────────┬─────────┐
│ DEPARTMENT  │ DIVISION │     TEAM      │  LEAD   │
├─────────────┼──────────┼───────────────┼─────────┤
│ Engineering │ Backend  │ API Team      │ Alice   │
│             │          ├───────────────┼─────────┤
│             │          │ Database Team │ Bob     │
│             ├──────────┼───────────────┼─────────┤
│             │ Frontend │ UI Team       │ Charlie │
├─────────────┼──────────┼───────────────┼─────────┤
│ Marketing   │ Digital  │ SEO Team      │ Dave    │
│             │          ├───────────────┼─────────┤
│             │          │ Content Team  │ Eve     │
└─────────────┴──────────┴───────────────┴─────────┘
```

"Engineering" spans all of its teams; "Backend" spans its two teams.
Horizontal merging works the same way across a row - the HTML example in
[Renderers](#renderers) uses `tw.MergeHorizontal` to collapse repeated
"Quarter" header cells with a `colspan`.

Merging and widths interact: a merged cell's width is computed from the
span it covers, and `Behavior.Compact` (`Compact.Merge`) enables compact
width calculation for merged cells so the table does not over-allocate
space to spans. If merged columns come out wider than expected, that is
the first setting to check.

### Padding and merging together

Padding is per cell, so merged cells keep their padding on the visible
edges. A footer total often wants different padding from the body - set it
per section:

```go
Footer: tw.CellConfig{
	Padding: tw.CellPadding{
		Global:    tw.Padding{Left: "*", Right: "*"},
		PerColumn: []tw.Padding{{}, {}, {Bottom: "^"}, {Bottom: "^"}},
	},
	Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
},
```

Combined with `tw.MergeBoth` on the rows, this produces merged date and
description cells with a padded, right-aligned total row - the shape used
for invoice-style tables.

## The tw Package

The `tw` package (`github.com/olekukonko/tablewriter/tw`) holds the types
and helpers shared by the table, its configuration, and its renderers.
You already use it whenever you write `tw.AlignLeft` or `tw.On`. This page
tours the whole package so you know what is available.

### State

`tw.State` is a three-valued on/off switch. `tw.On` enables a feature,
`tw.Off` disables it, and `tw.Unknown` leaves the default in place. It is
the type behind every behavior flag, separator toggle, and line toggle in
the library.

```go
Settings: tw.Settings{
	Separators: tw.Separators{BetweenRows: tw.On},
	Lines:      tw.Lines{ShowFooterLine: tw.On},
}
```

`State` has helpers: `Enabled()` and `Disabled()` test the value,
`Default()` reports whether it is still unknown, `Toggle()` flips on to
off and back, `Cond(fn)` runs a function only when enabled, and `Or(other)`
falls back to another state when disabled. `String()` renders `"on"`,
`"off"`, or `"undefined"`.

### Alignment

`tw.Align` is a string type with four values: `tw.AlignLeft`,
`tw.AlignCenter`, `tw.AlignRight`, and `tw.AlignNone`.
`tw.AlignDefault` is an alias for `tw.AlignLeft`. `tw.Skip` is the empty
alignment, used in per-column lists to leave a column on the section
default. `Align.Validate()` reports an error for an unknown value.

`tw.Alignment` is the computed alignment for a cell - the result of
combining global and per-column settings. It has `Add`, `Set`, `Copy`, and
`String` methods, and `tw.MakeAlign(l int, align Align) Alignment` builds
one for a column of a given width.

`tw.CellAlignment` is the configuration form: a `Global` align plus a
`PerColumn` slice of overrides. See [Configuration](#configuration).

### Symbols and border styles

`tw.Symbols` is the interface a renderer uses to draw borders and
junctions: `Name`, `Center`, `Row`, `Column`, and the corner and junction
symbols `TopLeft`, `TopMid`, `TopRight`, `MidLeft`, `MidRight`,
`BottomLeft`, `BottomMid`, `BottomRight`, plus `HeaderLeft`, `HeaderMid`,
and `HeaderRight`.

`tw.NewSymbols(style tw.BorderStyle) Symbols` returns a built-in set. The
styles are:

`StyleNone`, `StyleASCII`, `StyleLight`, `StyleHeavy`, `StyleDouble`,
`StyleDoubleLong`, `StyleLightHeavy`, `StyleHeavyLight`,
`StyleLightDouble`, `StyleDoubleLight`, `StyleRounded`, `StyleMarkdown`,
`StyleGraphical`, `StyleMerger`, `StyleDotted`, `StyleArrow`,
`StyleStarry`, `StyleHearts`, `StyleCircuit`, `StyleNature`,
`StyleArtistic`, `Style8Bit`, `StyleChaos`, `StyleDots`, `StyleBlocks`,
`StyleZen`, `StyleVintage`, `StyleSketch`, `StyleArrowDouble`,
`StyleCelestial`, `StyleCyber`, `StyleRunic`, `StyleIndustrial`,
`StyleInk`, `StyleArcade`, `StyleBlossom`.

`StyleName` is the string form of the same list (`StyleNameASCII`,
`StyleNameLight`, and so on) for selecting a style by name.

For a fully custom look, `tw.NewSymbolCustom(name string) *SymbolCustom`
builds a set one symbol at a time with `WithRow`, `WithColumn`,
`WithTopLeft`, `WithTopMid`, `WithTopRight`, `WithMidLeft`, `WithCenter`,
`WithMidRight`, `WithBottomLeft`, `WithBottomMid`, and `WithBottomRight`,
plus `WithHeaderLeft`, `WithHeaderMid`, and `WithHeaderRight`. The matching
getters (`Row()`, `Column()`, `Center()`, and the rest) read the values
back, and `Name()` returns the set's name.

### Presets

A few ready-made values cover the common "turn it off" cases:

```go
tw.PaddingNone    // Padding{Left: "", Right: "", Top: "", Bottom: "", Overwrite: true}
tw.PaddingDefault // Padding{Left: " ", Right: " ", Overwrite: true}
tw.BorderNone     // Border{Left: Off, Right: Off, Top: Off, Bottom: Off}
tw.LinesNone      // Lines{ShowTop: Off, ShowBottom: Off, ShowHeaderLine: Off, ShowFooterLine: Off}
tw.SeparatorsNone // Separators{ShowHeader: Off, ShowFooter: Off, BetweenRows: Off, BetweenColumns: Off}
```

### Mapper and Slicer

`tw.Mapper[K, V]` is a generic ordered map used for per-column settings -
widths, merge scopes, and alignments all travel through it. Build one with
`tw.NewMapper[K, V]()`, `tw.NewMapperWithKeys[K, V](keys ...K)`, or
`tw.NewMapperFromPairs[K, V](pairs ...any)`. Convenience constructors
cover the common value types: `tw.NewIntMapper[K](keys ...K)`,
`tw.NewBoolMapper[K](keys ...K)`, and `tw.NewIdentityMapper[K](keys ...K)`.

```go
widths := tw.NewMapper[int, int]()
widths.Set(0, 20)
widths.Set(2, 12)

if w, ok := widths.Get(0); ok {
	fmt.Println("column 0 width:", w)
}
fmt.Println("columns:", widths.Keys())
fmt.Println("sorted:", widths.SortedKeys())
```

`Mapper` methods: `Set`, `Get`, `OK`, `Has`, `Delete`, `Clear`, `Len`,
`Keys`, `SortedKeys`, `Values`, `Each`, `Filter`, `MapValues`, `Clone`,
and `Slicer` (which converts the mapper to a `Slicer[KeyValuePair[K, V]]`).

`tw.Slicer[T]` is the matching generic slice type. `tw.NewSlicer[T]()`
creates one; `Append` and `Prepend` grow it, `Get` and `GetOK` read by
index, `First` and `Last` read the ends, `Len` and `IsEmpty` measure it,
`Has` tests an index, `Each`, `Filter`, `Map`, `Contains`, and `Find`
iterate and search it, and `Clone` copies it. `tw.SlicerToMapper` converts
a `Slicer[KeyValuePair[K, V]]` back into a `Mapper[K, V]`.

### Renderer types

The rendering surface lives in `tw` so custom renderers do not need to
import the `renderer` package:

- `tw.Renderer` - the interface every renderer implements (`Start`,
  `Header`, `Row`, `Footer`, `Line`, `Config`, `Close`, `Logger`).
- `tw.Rendition` - visual styling: `Borders`, `Symbols`, `Settings`, and
  `Streaming`.
- `tw.Renditioning` - the optional `Rendition(r Rendition)` interface for
  renderers that accept a new rendition after creation.
- `tw.Formatting` - the full formatting context handed to a renderer for a
  row: the `RowContext`, the `Level` (header, body, footer), whether the
  table has a footer, whether the row is a sub-row, and the normalized
  widths.
- `tw.RowContext` - layout state for a row: `Position`, `Location`,
  `Current`/`Previous`/`Next` cell maps, `Widths`, and `ColMaxWidths`.
  `GetCell(col)` reads one cell.
- `tw.CellContext` - one cell: `Data`, `Align`, `Padding`, `Width`, and
  `Merge`.
- `tw.MergeState` - how a cell spans: `Vertical`, `Horizontal`, and
  `Hierarchical`, each a `MergeStateOption` with `Present`, `Span`,
  `Start`, and `End`.
- `tw.Settings`, `tw.Separators`, `tw.Lines`, `tw.Border` - the visibility
  knobs described in [Renderers](#renderers).
- `tw.Position`, `tw.Location`, `tw.Level` - where a row sits in the table,
  each with a `Validate()` method.
- `tw.Caption` - table captions, built with `WithText`, `WithAlign`,
  `WithSpot`, and `WithWidth`.

### Configuration types

The configuration surface also lives in `tw`:

- `tw.CellConfig`, `tw.CellFormatting`, `tw.CellPadding`,
  `tw.CellAlignment`, `tw.CellWidth`, `tw.CellMerging`, `tw.CellFilter`,
  `tw.CellCallbacks` - the per-section template. See
  [Configuration](#configuration).
- `tw.Behavior` - table-wide behavior, including `Structs` (`tw.Struct`
  with `AutoHeader` and `Tags`).
- `tw.StreamConfig` - streaming mode: `Enable`, `StrictColumns`, and the
  deprecated `Widths`.
- `tw.Counter` and `tw.LineCounter` - line counting. `LineCounter` has
  `Total()` and `Write()`; attach one with `WithLineCounter()` and read it
  back with `Table.Counters()`.
- `tw.Control` - a single `Hide` state for a section. `tw.Compact` - a
  `Merge` state for compact width calculation on merged cells.

### Text helpers

Small functions used across the library, available for your own code too:

- `tw.Pad(s, padChar string, totalWidth int, alignment Align) string`,
  plus `tw.PadLeft`, `tw.PadRight`, and `tw.PadCenter`.
- `tw.Title(name string) string` - title-case a name.
- `tw.SplitCamelCase(src string) (entries []string)` - split a camel-case
  identifier into words.
- `tw.NormalizeNewLines(s string) string` - normalize line endings.
- `tw.IsNumeric(s string) bool` and `tw.IsIsNumericOrSpace(r rune) bool`.
- `tw.Max(a, b int) int` and `tw.Min(a, b int) int`.
- `tw.Or(cond bool, valid, inValid string) string` - pick one of two
  strings.
- `tw.BreakPoint(s string, limit int) int` - find a wrap point.
- `tw.Glyphs` - glyph tables used by the symbol styles.

## csv2table Command-Line Tool

`csv2table` is the command-line front end for TableWriter. It reads CSV
data from a file or standard input and prints a formatted table - no Go
code required. It is the fastest way to try the library, and a handy tool
in its own right for inspecting CSV files.

### Install

```bash
go install github.com/olekukonko/tablewriter/cmd/csv2table@latest
```

### Basic usage

Render a file:

```bash
csv2table -f test.csv
```

A positional file argument works too, and overrides `-f`:

```bash
csv2table test.csv
```

Pipe data in:

```bash
cat test.csv | csv2table -p=true
```

With no file and no `-p`, `csv2table` reads from standard input anyway, so
this also works:

```bash
cat test.csv | csv2table
```

Treat the first row as data instead of a header:

```bash
echo dance,with,me | csv2table -p=true -h=false
```

```
+-------+------+-----+
| dance | with | me  |
+-------+------+-----+
```

A typical run looks like this:

```bash
csv2table -f test.csv -h true -a left
```

### Flags

| Flag | Default | Purpose |
|---|---|---|
| `-f` | `""` | CSV file path, e.g. `-f sample.csv`. Empty means standard input unless `-p` is set. |
| `-d` | `","` | CSV delimiter, e.g. `"\|"` or `"\t"`. For tab, pass an actual tab or the literal `\t`. |
| `-h` | `true` | Treat the first row as a header. |
| `-a` | `"none"` | Global cell alignment: `none`, `left`, `right`, or `center`. `none` uses the renderer defaults. |
| `-p` | `false` | Read CSV from standard input. Overrides `-f` when both are set. |
| `-b` | `true` | Enable table borders and lines (the overall structure). |
| `-s` | `false` | Streaming mode: process rows one at a time. May not support all features, such as auto-hiding empty columns. |
| `-renderer` | `"blueprint"` | Table renderer: `blueprint`, `colorized`, `markdown`, `html`, `svg`, or `ocean`. |
| `-symbols` | `"light"` | Border symbol style: `light`, `ascii`, `heavy`, `double`, `rounded`, `markdown`, `graphical`, `dotted`, `arrow`, `starry`, `hearts`, `tech`, `nature`, `artistic`, `8-bit`, `chaos`, `dots`, `blocks`, `zen`, `none`. |
| `-wrap` | `"normal"` | Row auto-wrap mode: `normal`, `truncate`, `break`, or `none`. |
| `-infer` | `true` | Infer and normalize column counts when CSV rows are ragged. When `false`, a row with the wrong number of fields halts parsing with a CSV error. |
| `-maxwidth` | `0` | Maximum table width in characters. `0` means automatic: 90% of the terminal width, or content-based when the terminal size cannot be read. |
| `-debug` | `false` | Enable debug logging for TableWriter operations. |

The usage text is printed with `-h` - note that `-h` is already the
header flag, so there is no separate help flag; run `csv2table` with an
unknown flag to see the usage summary.

### Renderers

The `-renderer` flag picks the output format. `blueprint` is the default
Unicode table. `markdown` prints a Markdown table for pasting into docs,
`html` prints a `<table>` element, `svg` prints an SVG document, and
`colorized` prints an ANSI-colored table. `ocean` is the streaming
renderer - combine it with `-s` for row-by-row output.

Graphical renderers (`html`, `svg`, and friends) print without the leading
and trailing blank lines that the text renderers add for readability.

### Symbol styles

The `-symbols` flag selects the border characters. `light` is the default
Unicode set; `ascii` uses `+`, `-`, and `|`; `heavy` and `double` use
heavier line weights; `rounded` uses curved corners; `markdown` uses the
pipe style of Markdown tables. The named pictorial styles - `dotted`,
`arrow`, `starry`, `hearts`, `nature`, `artistic`, `8-bit`, `chaos`,
`dots`, `blocks`, `zen`, `tech` - are built from custom symbol sets. Use
`none` for a borderless table.

### Ragged CSV files

Real CSV files do not always have the same number of fields in every row.
With `-infer` on (the default), `csv2table` makes two passes: it allows
variable field counts, infers the column count, and normalizes short rows.
With `-infer=false`, the standard `encoding/csv` behavior applies and a
mismatched row stops the run with an error. Turn inference off when you
want malformed input to fail loudly instead of being padded silently.

Custom delimiters work the same way: `-d "|"` reads pipe-separated files,
and `-d "\t"` reads tab-separated files.

### Streaming mode

With `-s`, rows are rendered as they arrive instead of all at once:

```bash
tail -f access.log | csv2table -p=true -s=true -renderer ocean
```

Streaming mode has limits: features that need the whole table up front -
auto-hiding empty columns, for example - are not available while
streaming. Widths are fixed from the rows seen so far, and long cells are
truncated rather than reflowed.

### Examples

Render a CSV file as Markdown for documentation:

```bash
csv2table -f sales.csv -renderer markdown
```

Render a pipe-delimited file with heavy borders:

```bash
csv2table -f data.psv -d "|" -symbols heavy
```

Render a file with a capped width and truncated cells:

```bash
csv2table -f long.csv -maxwidth 100 -wrap truncate
```

Watch a growing file as a live table:

```bash
tail -f events.csv | csv2table -p=true -s=true
```

### How it works

`csv2table` is a thin wrapper around the library: it builds a CSV reader
from the file or standard input, picks symbols and a renderer from the
flags, computes the table width (from `-maxwidth`, or 90% of the terminal
width when the flag is `0`), and renders through `tablewriter` with
`WithRenderer` and `WithTableMax`. Everything the tool can do, the library
can do - if you outgrow the flags, the same calls in Go give you full
control. See [Configuration](#configuration) and
[Renderers](#renderers).
