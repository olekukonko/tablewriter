package twwidth

import "testing"

var benchInputs = []string{
	"plain ascii cell content here",
	"\x1b[31mred\x1b[0m",
	"\x1b[1;38;5;208mbold orange\x1b[0m and more",
	"\x1b]8;;https://example.com\x1b\\link text\x1b]8;;\x1b\\",
	"\x1bPtmux;\x1b\\abc",
}

func BenchmarkWidthEscape(b *testing.B) {
	for _, s := range benchInputs {
		b.Run("", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = WidthNoCache(s)
			}
		})
	}
}
