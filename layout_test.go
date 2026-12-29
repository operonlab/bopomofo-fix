package main

import (
	"testing"
)

func TestDetectPositiveCases(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"nihao", "su3cl3", "ㄋㄧˇ ㄏㄠˇ"},
		{"ji3", "ji3ul3", "ㄨㄛˇ ㄧㄠˇ"},
		{"mixed_sentence", "幫我跑一下 su3cl3 謝謝", "ㄋㄧˇ ㄏㄠˇ"},
		{"with_first_tone_space", "5j/ w96j0", "ㄓㄨㄥ ㄊㄞˊ ㄨㄢ"},
		{"punctuation_final", "ej3g/4", "ㄍㄨˇ ㄕㄥˋ"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matches := Detect(tc.in, 0.70)
			if len(matches) == 0 {
				t.Fatalf("expected match for %q, got none", tc.in)
			}
			if matches[0].Zhuyin != tc.want {
				t.Fatalf("for %q: got %q, want %q (orig=%q)", tc.in, matches[0].Zhuyin, tc.want, matches[0].Original)
			}
		})
	}
}

func TestDetectClassicPhrases(t *testing.T) {
	// 你好 = su3cl3 (ㄋㄧˇㄏㄠˇ)
	// 我 = ji3 (ㄨㄛˇ)
	// 要 = ul4 (ㄧㄠˋ)
	// 謝謝 = v,4v,4 (ㄒㄧㄝˋ? wait v=ㄒ, u=ㄧ, ,=ㄝ, 4=ˋ -> vu,4)
	// 台灣 = w96j0 (ㄊㄞˊㄨㄢ)
	// 可以 = dk3u3 (ㄎㄜˇㄧˇ)
	// 幫我 = 1; ji3 (ㄅㄤ ㄨㄛˇ)
	// 中我 = 5j/ ji3 (ㄓㄨㄥ ㄨㄛˇ)
	cases := []struct {
		in   string
		want string
	}{
		{"su3cl3", "ㄋㄧˇ ㄏㄠˇ"},
		{"ji3ul4", "ㄨㄛˇ ㄧㄠˋ"},
		{"vu,4vu,4", "ㄒㄧㄝˋ ㄒㄧㄝˋ"},
		{"w96j0", "ㄊㄞˊ ㄨㄢ"},
		{"dk3u3", "ㄎㄜˇ ㄧˇ"},
		{"1; ji3", "ㄅㄤ ㄨㄛˇ"},
		{"5j/ ji3", "ㄓㄨㄥ ㄨㄛˇ"},
		{"1;ji3t86u uv84uw0 rup el mv/62k7wu0 fu4", "ㄅㄤ ㄨㄛˇ ㄔㄚˊ ㄧ ㄒㄧㄚˋ ㄊㄧㄢ ㄐㄧㄣ ㄍㄠ ㄒㄩㄥˊ ㄉㄜ˙ ㄊㄧㄢ ㄑㄧˋ"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			matches := Detect(tc.in, 0.65)
			if len(matches) == 0 {
				t.Fatalf("expected match for %q, got none", tc.in)
			}
			if matches[0].Zhuyin != tc.want {
				t.Fatalf("for %q: got %q, want %q (orig=%q)", tc.in, matches[0].Zhuyin, tc.want, matches[0].Original)
			}
		})
	}
}

func TestDetectNoFalsePositives(t *testing.T) {
	negatives := []struct {
		name string
		in   string
	}{
		{"normal_english", "hello world please check the status"},
		{"url", "https://example.com/su3cl3/ji3ul4"},
		{"code_fence", "```go\nsu3cl3 := 1\n```"},
		{"inline_code", "run `su3cl3` in terminal"},
		{"path", "/usr/local/share/example/app/main.go"},
		{"rel_path", "./scripts/check_status.py"},
		{"hex_hash", "42b6ed030f1c102f8"},
		{"version", "v1.2.3"},
		{"common_dev", "git commit -m fix API JSON HTTP 404 s3 v2 k8s"},
		{"filename", "main.go README.md test_flow.py"},
		{"camel_case", "userPromptSubmit AdditionalContext"},
		{"numbers", "2026 12 29 1000"},
		{"hw_x86", "upgrade x86 to arm64"},
		{"short_ai3", "check ai3 model"},
		{"short_p3", "check p3 key"},
		{"short_do3", "run do3 step"},
		{"short_go4", "use go4 tag"},
		{"short_to4", "jump to4 line"},
	}
	for _, tc := range negatives {
		t.Run(tc.name, func(t *testing.T) {
			matches := Detect(tc.in, 0.70)
			if len(matches) != 0 {
				t.Fatalf("unexpected match for %s (%q): %+v", tc.name, tc.in, matches)
			}
		})
	}
}

func TestFormatHintInlineWindow(t *testing.T) {
	prompt := "這是一段非常長而且前面有很多字的說明文字幫我檢查一下 su3cl3 是不是忘記切換輸入法然後後面還有很多字"
	matches := Detect(prompt, 0.70)
	if len(matches) == 0 {
		t.Fatalf("expected match for prompt")
	}
	hint := formatHint(prompt, matches, false)
	if hint == "" {
		t.Fatalf("expected non-empty hint")
	}
	if len(matches) != 1 || matches[0].Zhuyin != "ㄋㄧˇ ㄏㄠˇ" {
		t.Fatalf("unexpected matches: %+v", matches)
	}
}

// A syllable typed entirely on digit keys (站 504, 半 104, 但 204) looks like a number.
// It counts only right after a Daqian syllable with no tone key, where the space is that
// syllable's 1st tone.
func TestDetectDigitOnlySyllables(t *testing.T) {
	cases := []struct{ in, orig, want string }{
		{"我在 w961o3tk 504 開會", "w961o3tk 504", "ㄊㄞˊ ㄅㄟˇ ㄔㄜ ㄓㄢˋ"},
		{"ji3 y94 w96 1o3 tk 504", "ji3 y94 w96 1o3 tk 504", "ㄨㄛˇ ㄗㄞˋ ㄊㄞˊ ㄅㄟˇ ㄔㄜ ㄓㄢˋ"},
		{"w961o3tk 504g;4", "w961o3tk 504g;4", "ㄊㄞˊ ㄅㄟˇ ㄔㄜ ㄓㄢˋ ㄕㄤˋ"},
		{"w961o3tk 504 ji3", "w961o3tk 504 ji3", "ㄊㄞˊ ㄅㄟˇ ㄔㄜ ㄓㄢˋ ㄨㄛˇ"},
	}
	for _, tc := range cases {
		m := Detect(tc.in, 0.65)
		if len(m) != 1 || m[0].Zhuyin != tc.want || m[0].Original != tc.orig {
			t.Errorf("%q: got %+v, want %q", tc.in, m, tc.want)
		}
	}
}

func TestDigitsStayNumbers(t *testing.T) {
	for _, tc := range []struct{ in, orig string }{
		{"HTTP 504", ""},
		{"error 504 gateway", ""},
		{"room 504", ""},
		{"504 104 204", ""},
		{"go 504", ""},
		{"model 504", ""},
		{"rup 504", ""},          // letters only: no sign of Daqian typing
		{"su3cl3 504", "su3cl3"}, // tone already typed, so the space is a real space
		{"w961o3tk  504", "w961o3tk"},
		{"w961o3tk，504", "w961o3tk"},
		{"w961o3tk 2026", "w961o3tk"},
		{"w961o3tk 404", "w961o3tk"},
		{"w961o3tk 100", "w961o3tk"},
		{"w961o3tk 10", "w961o3tk"}, // no tone key: too close to a plain number
	} {
		got := ""
		if m := Detect(tc.in, 0.65); len(m) > 0 {
			got = m[0].Original
		}
		if got != tc.orig {
			t.Errorf("%q: matched %q, want %q", tc.in, got, tc.orig)
		}
	}
}
