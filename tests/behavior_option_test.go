package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// WithBehavior used to replace the whole Behavior, so setting one field
// switched off the default trimming and dropped the default struct tags.
func TestWithBehaviorKeepsUnsetDefaults(t *testing.T) {
	t.Run("trimming", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithBehavior(tw.Behavior{AutoHide: tw.On}))
		table.Header("Name", "Empty")
		table.Append("  alice  ", "")
		table.Append("\nbob\n", "")
		table.Render()

		expected := `
	┌───────┐
	│ NAME  │
	├───────┤
	│ alice │
	│ bob   │
	└───────┘
`
		if !visualCheck(t, "WithBehaviorTrimming", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("struct tags", func(t *testing.T) {
		type user struct {
			Name   string `json:"full_name"`
			Secret string `json:"-"`
		}
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithBehavior(tw.Behavior{Structs: tw.Struct{AutoHeader: tw.On}}))
		table.Bulk([]user{{Name: "alice", Secret: "x"}})
		table.Render()

		expected := `
	┌───────────┐
	│ FULL NAME │
	├───────────┤
	│ alice     │
	└───────────┘
`
		if !visualCheck(t, "WithBehaviorStructTags", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("explicit off", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithBehavior(tw.Behavior{TrimSpace: tw.Off}))
		table.Header("Name")
		table.Append("  a  ")
		table.Render()

		expected := `
	┌───────┐
	│ NAME  │
	├───────┤
	│   a   │
	└───────┘
`
		if !visualCheck(t, "WithBehaviorExplicitOff", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}
