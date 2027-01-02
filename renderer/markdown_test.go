package renderer

import (
	"strings"
	"testing"
)

func TestMarkdownEscapeContent(t *testing.T) {
	m := NewMarkdown()
	for _, tc := range []struct{ input, want string }{
		{"|東京||Zürich|", "\\|東京\\|\\|Zürich\\|"},
		{"a\\|b\\\\|c", "a\\|b\\\\\\|c"},
		{"a\xff|b", "a\xff\\|b"},
	} {
		if got := m.EscapeContent(tc.input); got != tc.want {
			t.Errorf("EscapeContent(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func BenchmarkMarkdownEscapeContent(b *testing.B) {
	m := NewMarkdown()
	for _, tc := range []struct{ name, text string }{
		{"plain", "ordinary cell"},
		{"short", "fast|slow"},
		{"escaped", strings.Repeat("a\\|b ", 64)},
		{"mixed", strings.Repeat("東京|Zürich\\|Paris ", 64)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				m.EscapeContent(tc.text)
			}
		})
	}
}
