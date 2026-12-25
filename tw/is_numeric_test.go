package tw

import "testing"

// IsNumeric used to accept everything strconv.ParseFloat does, which includes
// the words "NaN", "Inf" and "Infinity" and hexadecimal floats.
func TestIsNumericRejectsNonNumbers(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"NaN", false},
		{"nan", false},
		{"Inf", false},
		{"+inf", false},
		{"-Infinity", false},
		{"infinity", false},
		{"0x1p-2", false},
		{"0x1F", false},
		{"1_000", false},
		{"", false},
		{"   ", false},
		{"abc", false},
		{"1.2.3", false},
		{"-", false},
		{".", false},
		{"e5", false},

		{"0", true},
		{"42", true},
		{"-7", true},
		{"+7", true},
		{" 12 ", true},
		{"3.14", true},
		{"-0.5", true},
		{".5", true},
		{"5.", true},
		{"1e10", true},
		{"1.5E-3", true},
		{"007", true},
		{"123456789012345678901234567890", true},
		{"1e999", true},
	}
	for _, tc := range tests {
		if got := IsNumeric(tc.in); got != tc.want {
			t.Errorf("IsNumeric(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
