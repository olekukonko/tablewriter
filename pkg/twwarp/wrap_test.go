// Copyright 2014 Oleku Konko All rights reserved.
// Use of this source code is governed by a MIT
// license that can be found in the LICENSE file.

// This module is a Table Writer  API for the Go Programming Language.
// The protocols were written in pure Go and works on windows and unix systems

package twwarp

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

var (
	testDir = "./_data"
	text    = "The quick brown fox jumps over the lazy dog."
)

// checkEqual compares two values and fails the test if they are not equal
func checkEqual(t *testing.T, got, want interface{}, msgs ...interface{}) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		var buf bytes.Buffer
		buf.WriteString(fmt.Sprintf("got:\n[%v]\nwant:\n[%v]\n", got, want))
		for _, v := range msgs {
			buf.WriteString(fmt.Sprint(v))
		}
		t.Error(buf.String())
	}
}

func TestDisplayWidth(t *testing.T) {
	input := "Česká řeřicha"
	want := 13
	if twwidth.IsEastAsian() {
		want = 14
	}
	if n := twwidth.Width(input); n != want {
		t.Errorf("Wants: %d Got: %d", want, n)
	}
	input = "\033[43;30m" + input + "\033[00m"
	checkEqual(t, twwidth.Width(input), want)

	input = "\033]8;;idea://open/?file=/path/somefile.php&line=12\033\\some URL\033]8;;\033\\"
	checkEqual(t, twwidth.Width(input), 8)
}

func TestSplitWords(t *testing.T) {
	for _, tt := range []struct {
		in  string
		out []string
	}{{
		in:  "",
		out: []string{},
	}, {
		in:  "a",
		out: []string{"a"},
	}, {
		in:  "a b",
		out: []string{"a", "b"},
	}, {
		in:  "   a   b   ",
		out: []string{"a", "b"},
	}, {
		in:  "\r\na\t\t \r\t b\r\n  ",
		out: []string{"a", "b"},
	}} {
		t.Run(tt.in, func(t *testing.T) {
			got := SplitWords(tt.in)
			if !reflect.DeepEqual(tt.out, got) {
				t.Errorf("want=%s, got=%s", tt.out, got)
			}
		})
	}
}

func TestUnicode(t *testing.T) {
	input := "Česká řeřicha"
	var wordsUnicode []string
	if twwidth.IsEastAsian() {
		wordsUnicode, _ = WrapString(input, 14)
	} else {
		wordsUnicode, _ = WrapString(input, 13)
	}
	// input contains 13 (or 14 for CJK) runes, so it fits on one line.
	checkEqual(t, len(wordsUnicode), 1)
}

func TestWrap(t *testing.T) {
	exp := []string{
		"The", "quick", "brown", "fox",
		"jumps", "over", "the", "lazy", "dog.",
	}

	got, _ := WrapString(text, 6)
	checkEqual(t, len(got), len(exp))
}

func TestWrapOneLine(t *testing.T) {
	exp := "The quick brown fox jumps over the lazy dog."
	words, _ := WrapString(text, 500)
	checkEqual(t, strings.Join(words, string(tw.Space)), exp)
}

func TestWrapString(t *testing.T) {
	want := []string{"ああああああああああああああああああああああああ", "あああああああ"}
	got, _ := WrapString("ああああああああああああああああああああああああ あああああああ", 55)
	checkEqual(t, got, want)
}

// WrapString was extremely memory greedy, it performed insane number of
// allocations for what it was doing. See BenchmarkWrapString for details.
func TestWrapStringAllocation(t *testing.T) {
	originalTextBytes, err := os.ReadFile(testDir + "/long-text.txt")
	if err != nil {
		t.Fatal(err)
	}
	originalText := string(originalTextBytes)

	wantWrappedBytes, err := os.ReadFile(testDir + "/long-text-wrapped.txt")
	if err != nil {
		t.Fatal(err)
	}
	wantWrappedText := string(wantWrappedBytes)

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	heapAllocBefore := int64(ms.HeapAlloc / 1024 / 1024)

	// When
	gotLines, gotLim := WrapString(originalText, 80)

	// Then
	wantLim := 80
	if gotLim != wantLim {
		t.Errorf("Invalid limit: want=%d, got=%d", wantLim, gotLim)
	}

	gotWrappedText := strings.Join(gotLines, "\n")
	if gotWrappedText != wantWrappedText {
		t.Errorf("Invalid lines: want=\n%s\n got=\n%s", wantWrappedText, gotWrappedText)
	}

	runtime.ReadMemStats(&ms)
	heapAllocAfter := int64(ms.HeapAlloc / 1024 / 1024)
	heapAllocDelta := heapAllocAfter - heapAllocBefore
	if heapAllocDelta > 1 {
		t.Fatalf("heap allocation should not be greater than 1Mb, got=%dMb", heapAllocDelta)
	}
}

// A no-break space binds a number to its unit: "١٠٠ كم" (Arabic-Indic digits),
// "50 €" with U+202F, "1 000" with U+2007. It is not a place to end a line, and
// it is kept as it was written instead of turning into an ordinary space.
func TestWrapStringKeepsNoBreakSpaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		lim  int
		want []string
	}{
		{"arabic digits and unit", "المسافة ١٠٠\u00a0كم", 10, []string{"المسافة", "١٠٠\u00a0كم"}},
		{"narrow no-break space before a currency", "الثمن 50\u202f€ نقدا", 8, []string{"الثمن", "50\u202f€", "نقدا"}},
		{"figure space in a number", "a 1\u2007000", 4, []string{"a", "1\u2007000"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := WrapString(tc.in, tc.lim)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WrapString(%q, %d) = %q, want %q", tc.in, tc.lim, got, tc.want)
			}
			got, _ = WrapStringWithSpaces(tc.in, tc.lim)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WrapStringWithSpaces(%q, %d) = %q, want %q", tc.in, tc.lim, got, tc.want)
			}
		})
	}

	if got, want := SplitWords("a\u00a0b c"), []string{"a\u00a0b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("SplitWords = %q, want %q", got, want)
	}
}

func TestWrapStringWithSpacesMultiByteLastWord(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		lim  int
		want []string
	}{
		// The core content ends after the last rune, not after its first
		// byte: measuring a cut rune as its broken remainder made the last
		// word look narrower than it is, so it was placed on a line that
		// cannot hold it.
		{"last word is one wide rune", "a あ", 1, []string{"a", "あ"}},
		{"last word fits next to the first", "aaa あ", 5, []string{"aaa", "あ"}},
		{"last word is two wide runes", "aaa ああ", 7, []string{"aaa", "ああ"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, lim := WrapStringWithSpaces(tc.in, tc.lim)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WrapStringWithSpaces(%q, %d) = %q, want %q", tc.in, tc.lim, got, tc.want)
			}

			// The limit handed back to the caller sizes the lines the
			// function returns, so none of them may exceed it.
			for _, line := range got {
				if w := twwidth.Width(line); w > lim {
					t.Errorf("line %q is %d columns wide, above the returned limit %d", line, w, lim)
				}
			}
		})
	}

	// The same input without leading or trailing spaces must wrap exactly as
	// the plain wrapper does.
	for _, in := range []string{"a あ", "aaa あ", "aaa ああ", "aa bb あ"} {
		got, _ := WrapStringWithSpaces(in, 5)
		want, _ := WrapString(in, 5)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("WrapStringWithSpaces(%q, 5) = %q, WrapString = %q", in, got, want)
		}
	}
}

func TestWrapStringWithSpacesLeadingSpaces(t *testing.T) {
	for _, tc := range []struct {
		name    string
		in      string
		lim     int
		want    []string
		wantLim int
	}{
		{"leading spaces reduce line budget", "    hello world foo bar", 10, []string{"    hello", "    world", "    foo", "    bar"}, 10},
		{"trailing spaces do not move a word", "  hello world   ", 13, []string{"  hello world   "}, 13},
		{"leading spaces wider than limit", "      foo bar", 4, []string{"      foo", "      bar"}, 9},
		{"leading spaces plus long word raises limit", "    abcdefgh ij", 10, []string{"    abcdefgh", "    ij"}, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, lim := WrapStringWithSpaces(tc.in, tc.lim)
			if !reflect.DeepEqual(got, tc.want) || lim != tc.wantLim {
				t.Errorf("WrapStringWithSpaces(%q, %d) = (%q, %d), want (%q, %d)", tc.in, tc.lim, got, lim, tc.want, tc.wantLim)
			}
			for _, line := range got {
				if w := twwidth.Width(strings.TrimRight(line, " ")); w > lim {
					t.Errorf("line %q has width %d, exceeds returned limit %d", line, w, lim)
				}
			}
		})
	}
}

func TestWrapWords(t *testing.T) {
	long := strings.Repeat("x", 50000)
	wide := strings.Repeat("あ", 25000)

	for _, tc := range []struct {
		name  string
		words []string
		spc   int
		lim   int
		want  [][]string
	}{
		// A last word wider than lim used to leave the break chain unterminated.
		{"single word over limit", []string{"hello"}, 1, 3, [][]string{{"hello"}}},
		{"last word over limit", []string{"aaa", "bbbb"}, 1, 3, [][]string{{"aaa"}, {"bbbb"}}},
		{"last of three over limit", []string{"a", "b", "cccc"}, 1, 3, [][]string{{"a", "b"}, {"cccc"}}},
		{"every word over limit", []string{"aaaa", "bbbb"}, 1, 3, [][]string{{"aaaa"}, {"bbbb"}}},
		{"wide runes over limit", []string{"ああ", "いいい"}, 1, 4, [][]string{{"ああ"}, {"いいい"}}},
		{"zero limit", []string{"x"}, 1, 0, [][]string{{"x"}}},

		// Unaffected shapes, kept so the fix is pinned to the last-word case.
		{"empty", nil, 1, 3, nil},
		{"single word at limit", []string{"abc"}, 1, 3, [][]string{{"abc"}}},
		{"single word under limit", []string{"ab"}, 1, 3, [][]string{{"ab"}}},
		{"over-limit word not last", []string{"aaaa", "b"}, 1, 3, [][]string{{"aaaa"}, {"b"}}},
		{"wraps at limit", []string{"the", "quick", "brown", "fox"}, 1, 10, [][]string{{"the", "quick"}, {"brown", "fox"}}},
		{"one word per line", []string{"the", "quick", "brown", "fox"}, 1, 5, [][]string{{"the"}, {"quick"}, {"brown"}, {"fox"}}},
		{"all on one line", []string{"a", "b", "c"}, 1, 100, [][]string{{"a", "b", "c"}}},
		{"no space between words", []string{"aaa", "bbb"}, 0, 3, [][]string{{"aaa"}, {"bbb"}}},

		// A squared slack above math.MaxInt32 used to leave a line without a break.
		{"long word last", []string{"a", long}, 1, 50000, [][]string{{"a"}, {long}}},
		{"long word in the middle", []string{"a", long, "b"}, 1, 80, [][]string{{"a"}, {long}, {"b"}}},
		{"long word of wide runes", []string{"あ", wide}, 1, 50000, [][]string{{"あ"}, {wide}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan [][]string, 1)
			go func() { done <- WrapWords(tc.words, tc.spc, tc.lim, defaultPenalty) }()
			select {
			case got := <-done:
				checkEqual(t, got, tc.want)
			case <-time.After(5 * time.Second):
				t.Fatalf("WrapWords(%d words, %d, %d) did not return", len(tc.words), tc.spc, tc.lim)
			}
		})
	}
}

// Before optimization:
// BenchmarkWrapString-16    	       1	2490331031 ns/op	2535184104 B/op	50905550 allocs/op
// After optimization:
// BenchmarkWrapString-16    	    1652	    658098 ns/op	    230223 B/op	    5176 allocs/op
func BenchmarkWrapString(b *testing.B) {
	d, err := os.ReadFile(testDir + "/long-text.txt")
	s := string(d)
	b.SetBytes(int64(len(s)))
	b.ResetTimer()
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		WrapString(s, 128)
	}
}

func BenchmarkWrapStringWithSpaces(b *testing.B) {
	d, err := os.ReadFile(testDir + "/long-text.txt")
	s := string(d)
	b.SetBytes(int64(len(s)))
	b.ResetTimer()
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		WrapStringWithSpaces(s, 128)
	}
}

func TestWrapWordsBreakCost(t *testing.T) {
	// An overlong line can still win when its penalty is small.
	words := []string{"abc", "de", "fghij"}
	want := [][]string{{"abc", "de"}, {"fghij"}}
	if got := WrapWords(words, 1, 5, 1); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func BenchmarkWrapWordsParagraph(b *testing.B) {
	for _, count := range []int{1, 10, 30} {
		words := strings.Fields(strings.Repeat("The build completed with warnings and the report is available in the artifacts directory. ", count))
		b.Run(fmt.Sprintf("%d_words", len(words)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				WrapWords(words, 1, 40, defaultPenalty)
			}
		})
	}
}

func TestSplitLongWordsSplitsAcrossNoBreakSpaces(t *testing.T) {
	for _, space := range []string{"\u00a0", "\u2007", "\u202f"} {
		in := "price" + space + "100" + space + "km"
		const limit = 6
		lines, got := WrapString(SplitLongWords(in, limit), limit)
		if got != limit {
			t.Errorf("WrapString(SplitLongWords(%q)) widened the limit to %d: %q", in, got, lines)
		}
		if joined := strings.Join(lines, ""); joined != in {
			t.Errorf("lines of %q join to %q", in, joined)
		}
	}
}

func TestSplitLongWordsWithSpaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		lim  int
		want []string
	}{
		{"no leading spaces", "abcdefgh ij", 4, []string{"abcd", "efgh", "ij"}},
		{"words fit", "  ab cd", 6, []string{"  ab", "  cd"}},
		{"word fits only without the spaces", "  abcdef", 6, []string{"  abcd", "  ef"}},
		{"wide characters", " 日本語", 4, []string{" 日", " 本", " 語"}},
		{"leading spaces wider than limit", "        abcde", 6, []string{"  abcd", "  e"}},
		{"no room for leading spaces", "  日本", 2, []string{"日", "本"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, lim := WrapStringWithSpaces(SplitLongWordsWithSpaces(tc.in, tc.lim), tc.lim)
			if !reflect.DeepEqual(got, tc.want) || lim > tc.lim {
				t.Errorf("lines of %q at %d = (%q, %d), want %q", tc.in, tc.lim, got, lim, tc.want)
			}
		})
	}
}
