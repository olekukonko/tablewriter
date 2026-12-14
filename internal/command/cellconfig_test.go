package command

import (
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

func TestHeaderCellConfig(t *testing.T) {
	tests := []struct {
		name      string
		align     string
		wrap      string
		wantAlign tw.Align
		wantWrap  int
	}{
		{name: "defaults", align: "none", wrap: "normal", wantAlign: tw.AlignCenter, wantWrap: tw.WrapNormal},
		{name: "left", align: "left", wrap: "truncate", wantAlign: tw.AlignLeft, wantWrap: tw.WrapTruncate},
		{name: "right", align: "right", wrap: "break", wantAlign: tw.AlignRight, wantWrap: tw.WrapBreak},
		{name: "center", align: "center", wrap: "none", wantAlign: tw.AlignCenter, wantWrap: tw.WrapNone},
		{name: "invalid falls back", align: "bogus", wrap: "bogus", wantAlign: tw.AlignCenter, wantWrap: tw.WrapTruncate},
		{name: "empty falls back", align: "", wrap: "", wantAlign: tw.AlignCenter, wantWrap: tw.WrapTruncate},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HeaderCellConfig(tc.align, tc.wrap)
			if got.Alignment.Global != tc.wantAlign {
				t.Fatalf("Alignment=%v, want %v", got.Alignment.Global, tc.wantAlign)
			}
			if got.Formatting.AutoWrap != tc.wantWrap {
				t.Fatalf("AutoWrap=%v, want %v", got.Formatting.AutoWrap, tc.wantWrap)
			}
			if got.Formatting.AutoFormat != tw.On {
				t.Fatalf("AutoFormat=%v, want %v", got.Formatting.AutoFormat, tw.On)
			}
			if got.Padding.Global.Left != " " || got.Padding.Global.Right != " " {
				t.Fatalf("Padding=%#v, want one space on each side", got.Padding.Global)
			}
		})
	}
}

func TestRowCellConfig(t *testing.T) {
	tests := []struct {
		name      string
		align     string
		wrap      string
		wantAlign tw.Align
		wantWrap  int
	}{
		{name: "defaults", align: "none", wrap: "normal", wantAlign: tw.AlignLeft, wantWrap: tw.WrapNormal},
		{name: "left", align: "left", wrap: "truncate", wantAlign: tw.AlignLeft, wantWrap: tw.WrapTruncate},
		{name: "right", align: "right", wrap: "break", wantAlign: tw.AlignRight, wantWrap: tw.WrapBreak},
		{name: "center", align: "center", wrap: "none", wantAlign: tw.AlignCenter, wantWrap: tw.WrapNone},
		{name: "invalid falls back", align: "bogus", wrap: "bogus", wantAlign: tw.AlignLeft, wantWrap: tw.WrapNormal},
		{name: "empty falls back", align: "", wrap: "", wantAlign: tw.AlignLeft, wantWrap: tw.WrapNormal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RowCellConfig(tc.align, tc.wrap)
			if got.Alignment.Global != tc.wantAlign {
				t.Fatalf("Alignment=%v, want %v", got.Alignment.Global, tc.wantAlign)
			}
			if got.Formatting.AutoWrap != tc.wantWrap {
				t.Fatalf("AutoWrap=%v, want %v", got.Formatting.AutoWrap, tc.wantWrap)
			}
			if got.Padding.Global.Left != " " || got.Padding.Global.Right != " " {
				t.Fatalf("Padding=%#v, want one space on each side", got.Padding.Global)
			}
		})
	}
}
