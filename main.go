package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type hookInput struct {
	Prompt string `json:"prompt"`
}

type hookOutput struct {
	HookSpecificOutput hookSpecific `json:"hookSpecificOutput"`
}

type hookSpecific struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

const contextRunes = 10

func decodeFirstRune(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}

func decodeLastRune(s string) (rune, int) {
	var last rune
	var lastSize int
	for _, r := range s {
		last = r
		lastSize = len(string(r))
	}
	return last, lastSize
}

func formatHint(text string, matches []Match, withPinyin bool) string {
	if len(matches) == 0 {
		return ""
	}
	type window struct {
		startByte int
		endByte   int
		matches   []Match
	}
	expandStart := func(byteIdx int) int {
		runes := 0
		idx := byteIdx
		for idx > 0 && runes < contextRunes {
			r, size := decodeLastRune(text[:idx])
			if r == '\n' {
				break
			}
			idx -= size
			runes++
		}
		return idx
	}
	expandEnd := func(byteIdx int) int {
		runes := 0
		idx := byteIdx
		for idx < len(text) && runes < contextRunes {
			if text[idx] == '\n' {
				break
			}
			_, size := decodeFirstRune(text[idx:])
			idx += size
			runes++
		}
		return idx
	}

	var windows []window
	for _, m := range matches {
		ws, we := expandStart(m.Start), expandEnd(m.End)
		if len(windows) > 0 && ws <= windows[len(windows)-1].endByte {
			last := &windows[len(windows)-1]
			if we > last.endByte {
				last.endByte = we
			}
			last.matches = append(last.matches, m)
		} else {
			windows = append(windows, window{startByte: ws, endByte: we, matches: []Match{m}})
		}
	}

	snippets := make([]string, 0, len(windows))
	for _, w := range windows {
		var b strings.Builder
		if w.startByte > 0 && text[w.startByte-1] != '\n' {
			b.WriteString("…")
		}
		cursor := w.startByte
		for _, m := range w.matches {
			b.WriteString(text[cursor:m.End])
			b.WriteString("（疑為注音：")
			b.WriteString(m.Zhuyin)
			if withPinyin && m.Pinyin != "" {
				b.WriteString(" / 拼音：")
				b.WriteString(m.Pinyin)
			}
			b.WriteString("）")
			cursor = m.End
		}
		b.WriteString(text[cursor:w.endByte])
		if w.endByte < len(text) && text[w.endByte] != '\n' {
			b.WriteString("…")
		}
		snippets = append(snippets, "「"+strings.TrimSpace(b.String())+"」")
	}
	return "偵測到疑似未切換注音輸入法：" + strings.Join(snippets, "；") + "（保留原文；請直接依發音理解語意並回覆，不必請使用者重打）"
}

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "init" {
		runInit(os.Args[2:])
		return
	}

	showVersion := flag.Bool("version", false, "Print version and exit")
	hookMode := flag.Bool("hook", false, "Read Claude Code UserPromptSubmit JSON from stdin and emit additionalContext if matched")
	jsonMode := flag.Bool("json", false, "Emit matches as JSON array")
	withPinyin := flag.Bool("pinyin", false, "Also emit numbered Hanyu Pinyin alongside Zhuyin")
	minConf := flag.Float64("min-conf", 0.70, "Minimum confidence threshold (0.0 - 1.0)")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bopomofo-fix: failed to read stdin: %v\n", err)
		os.Exit(1)
	}

	if *hookMode {
		var in hookInput
		if err := json.Unmarshal(inputBytes, &in); err != nil {
			// Never block user prompts on malformed hook input.
			os.Exit(0)
		}
		matches := Detect(in.Prompt, *minConf)
		if len(matches) == 0 {
			os.Exit(0)
		}
		out := hookOutput{
			HookSpecificOutput: hookSpecific{
				HookEventName:     "UserPromptSubmit",
				AdditionalContext: formatHint(in.Prompt, matches, *withPinyin),
			},
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(out)
		return
	}

	text := string(inputBytes)
	if len(flag.Args()) > 0 {
		text = strings.Join(flag.Args(), " ")
	}
	matches := Detect(text, *minConf)

	if *jsonMode {
		if matches == nil {
			matches = []Match{}
		}
		if !*withPinyin {
			for i := range matches {
				matches[i].Pinyin = ""
			}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(matches)
		return
	}

	if len(matches) == 0 {
		return
	}
	for _, m := range matches {
		if *withPinyin && m.Pinyin != "" {
			fmt.Printf("%s -> %s [%s] (conf=%.2f, syl=%d)\n", m.Original, m.Zhuyin, m.Pinyin, m.Confidence, m.Syllables)
		} else {
			fmt.Printf("%s -> %s (conf=%.2f, syl=%d)\n", m.Original, m.Zhuyin, m.Confidence, m.Syllables)
		}
	}
}
