package tests

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/olekukonko/ll"
	"github.com/olekukonko/ll/lh"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// The table disables and suspends its logger unless debugging is on. It did so
// to the logger passed to WithLogger itself, so an application that handed its
// own logger to a table stopped logging altogether.
func TestWithLoggerLeavesCallersLoggerEnabled(t *testing.T) {
	var logs bytes.Buffer
	app := ll.New("app", ll.WithHandler(lh.NewTextHandler(&logs))).Enable()

	table := tablewriter.NewTable(io.Discard, tablewriter.WithLogger(app))
	table.Append("a", "b")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	if !app.Enabled() {
		t.Error("the caller's logger was disabled")
	}
	app.Info("still here")
	if !strings.Contains(logs.String(), "still here") {
		t.Errorf("the caller's logger no longer writes; log:\n%s", logs.String())
	}

	// Later option calls leave it alone as well.
	table.Options(tablewriter.WithDebug(false))
	if !app.Enabled() {
		t.Error("the caller's logger was disabled by a later Options call")
	}
}

// Without debugging the table itself stays quiet on the caller's handler, from
// WithLogger itself and the options after it to the last rendered line.
func TestWithLoggerTableIsQuietWithoutDebug(t *testing.T) {
	var logs bytes.Buffer
	app := ll.New("app", ll.WithHandler(lh.NewTextHandler(&logs))).Enable()

	table := tablewriter.NewTable(io.Discard,
		tablewriter.WithLogger(app),
		tablewriter.WithMaxWidth(80),
		tablewriter.WithRenderer(renderer.NewBlueprint()),
		tablewriter.WithRendition(tw.Rendition{Borders: tw.BorderNone}),
	)
	if logs.Len() != 0 {
		t.Errorf("table logged during construction:\n%s", logs.String())
	}
	table.Options(tablewriter.WithLogger(app), tablewriter.WithHeaderAlignment(tw.AlignLeft))
	if logs.Len() != 0 {
		t.Errorf("table logged in a later Options call:\n%s", logs.String())
	}
	table.Header("x", "y")
	table.Append("a", "b")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 0 {
		t.Errorf("table logged without debugging:\n%s", logs.String())
	}
}

// With debugging on, the table's messages reach the caller's handler, and a
// logger the caller keeps disabled is not switched on behind their back.
func TestWithLoggerDebugWritesToCallersHandler(t *testing.T) {
	var logs bytes.Buffer
	app := ll.New("app", ll.WithHandler(lh.NewTextHandler(&logs))).Disable()

	table := tablewriter.NewTable(io.Discard, tablewriter.WithLogger(app), tablewriter.WithDebug(true))
	table.Append("a", "b")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if logs.Len() == 0 {
		t.Error("debugging is on but nothing reached the caller's handler")
	}
	if app.Enabled() {
		t.Error("the caller's disabled logger was enabled")
	}
}
