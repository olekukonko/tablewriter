package twwidth

import "testing"

// The language was matched by prefix, so every locale whose code starts with
// "ko", "ja" or "zh" counted as CJK. Konkani (kok_IN) is one in glibc.
func TestIsCJKLocaleMatchesWholeLanguage(t *testing.T) {
	tests := []struct {
		locale string
		want   bool
	}{
		{"kok_in", false}, // Konkani
		{"kok", false},
		{"jam_jm", false}, // Jamaican Creole
		{"zha_cn", true},  // Zhuang: not a CJK language, but a CJK region
		{"zha", false},

		{"zh", true},
		{"zh_cn", true},
		{"zh-hans-cn", true},
		{"ja_jp", true},
		{"ko_kr", true},
		{"ko", true},
		{"zho_tw", true},
		{"jpn", true},
		{"kor_kr", true},
		{"chinese (simplified)_china", true},
		{"japanese_japan", true},
		{"korean", true},
		{"en_hk", true},
		{"en_us", false},
		{"de_de", false},
	}
	for _, tc := range tests {
		if got := isCJKLocale(tc.locale); got != tc.want {
			t.Errorf("isCJKLocale(%q) = %v, want %v", tc.locale, got, tc.want)
		}
	}
}

func TestCJKLocaleFromEnvironment(t *testing.T) {
	for _, name := range []string{EnvLCAll, EnvLCCtype} {
		t.Setenv(name, "")
	}
	t.Setenv(EnvLang, "kok_IN.UTF-8")
	if checkLocale() {
		t.Error("LANG=kok_IN.UTF-8 was detected as a CJK locale")
	}
	t.Setenv(EnvLang, "ko_KR.UTF-8")
	if !checkLocale() {
		t.Error("LANG=ko_KR.UTF-8 was not detected as a CJK locale")
	}
}
