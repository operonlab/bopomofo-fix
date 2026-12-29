package main

import (
	"strings"
	"testing"
)

func TestSyllableToPinyin(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"su3", "ni3"},
		{"cl3", "hao3"},
		{"ji3", "wo3"},
		{"ul4", "yao4"},
		{"fu/3", "qing3"},
		{"jp4", "wen4"},
		{"vu04", "xian4"},
		{"y94", "zai4"},
		{"ru3", "ji3"},
		{"2u03", "dian3"},
		{"5j/", "zhong1"},
		{"g/4", "sheng4"},
		{"xk7", "le5"},
		{"g4", "shi4"},
		{"y", "zi1"},
		{"5", "zhi1"},
		{"-", "er1"},
		{"u", "yi1"},
		{"j", "wu1"},
		{"m3", "yu3"},
		{"sm3", "nü3"},
		{"xm4", "lü4"},
		{"rm4", "ju4"},
		{"fm,4", "que4"},
		{"vm/", "xiong1"},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			if got := syllableToPinyin(tc.raw); got != tc.want {
				t.Fatalf("syllableToPinyin(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestFormatHintWithPinyin(t *testing.T) {
	prompt := "幫我修一下 ji3ul4 謝謝"
	matches := Detect(prompt, 0.70)
	if len(matches) == 0 {
		t.Fatalf("expected match")
	}
	hint := formatHint(prompt, matches, true)
	if !strings.Contains(hint, "疑為注音：ㄨㄛˇ ㄧㄠˋ / 拼音：wo3 yao4") {
		t.Fatalf("expected pinyin in hint, got: %q", hint)
	}
}
