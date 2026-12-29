package main

import (
	"regexp"
	"strings"
	"unicode"
)

// Daqian (standard Taiwanese Bopomofo) keyboard layout mapping.
// Case-insensitive for letters; punctuation keys match unshifted symbols.
var (
	initials = map[byte]string{
		'1': "ㄅ", 'q': "ㄆ", 'a': "ㄇ", 'z': "ㄈ",
		'2': "ㄉ", 'w': "ㄊ", 's': "ㄋ", 'x': "ㄌ",
		'e': "ㄍ", 'd': "ㄎ", 'c': "ㄏ",
		'r': "ㄐ", 'f': "ㄑ", 'v': "ㄒ",
		'5': "ㄓ", 't': "ㄔ", 'g': "ㄕ", 'b': "ㄖ",
		'y': "ㄗ", 'h': "ㄘ", 'n': "ㄙ",
	}

	medials = map[byte]string{
		'u': "ㄧ", 'j': "ㄨ", 'm': "ㄩ",
	}

	finals = map[byte]string{
		'8': "ㄚ", 'i': "ㄛ", 'k': "ㄜ", ',': "ㄝ",
		'9': "ㄞ", 'o': "ㄟ", 'l': "ㄠ", '.': "ㄡ",
		'0': "ㄢ", 'p': "ㄣ", ';': "ㄤ", '/': "ㄥ",
		'-': "ㄦ",
	}

	// Tone marks on Daqian layout. Space represents 1st tone (unmarked).
	tones = map[byte]string{
		'3': "ˇ",
		'4': "ˋ",
		'6': "ˊ",
		'7': "˙",
		' ': "",
	}
)

// Match represents a candidate garbled English-keyboard-as-Bopomofo span.
type Match struct {
	Original   string  `json:"original"`
	Zhuyin     string  `json:"zhuyin"`
	Pinyin     string  `json:"pinyin,omitempty"`
	Syllables  int     `json:"syllables"`
	Confidence float64 `json:"confidence"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
}

// Syllable is a parsed Bopomofo syllable.
type Syllable struct {
	Raw    string
	Zhuyin string
	Tone   byte // ' ', '3', '4', '6', '7'
	HasEnd bool // true if explicit tone key was present
}

var (
	codeFenceRE  = regexp.MustCompile("(?s)```.*?```")
	inlineCodeRE = regexp.MustCompile("`[^`]+`")
	urlRE        = regexp.MustCompile(`https?://\S+|www\.\S+`)
	// A candidate token uses only Daqian keys (plus spaces? We parse runs of tokens separately).
	tokenRE = regexp.MustCompile(`[A-Za-z0-9,.;/\-]+`)
	// Common paths, hex hashes, versions, or CLI flags are skipped before scoring.
	hexRE      = regexp.MustCompile(`^[0-9a-fA-F]{7,}$`)
	versionRE  = regexp.MustCompile(`^v?\d+(\.\d+){1,3}(-[0-9A-Za-z.]+)?$`)
	allDigitRE = regexp.MustCompile(`^\d+$`)
	// One toned syllable typed entirely on digit keys: 504 ㄓㄢˋ, 104 ㄅㄢˋ, 94 ㄞˋ, 54 ㄓˋ.
	digitSyllableRE = regexp.MustCompile(`^(?:[125]?[890]|5)[3467]$`)
)

// Small guard list of common English/dev tokens that might accidentally resemble
// a valid syllable (for example "s3", "go", "ok", "ls", "cp").
var commonWords = map[string]bool{
	"the": true, "and": true, "for": true, "are": true, "but": true, "not": true,
	"you": true, "all": true, "can": true, "her": true, "was": true, "one": true,
	"our": true, "out": true, "day": true, "get": true, "has": true, "him": true,
	"his": true, "how": true, "man": true, "new": true, "now": true, "old": true,
	"see": true, "two": true, "way": true, "who": true, "did": true, "its": true,
	"let": true, "put": true, "say": true, "she": true, "too": true, "use": true,
	"git": true, "run": true, "add": true, "set": true, "fix": true, "doc": true,
	"api": true, "cli": true, "url": true, "ssh": true, "sql": true, "llm": true,
	"asr": true, "tts": true, "mvp": true, "cpu": true, "gpu": true, "ram": true,
	"pdf": true, "png": true, "jpg": true, "mp4": true, "mp3": true, "wav": true,
	"csv": true, "xml": true, "yml": true, "env": true, "log": true, "tmp": true,
	"dev": true, "app": true, "web": true, "src": true, "bin": true, "lib": true,
	"dir": true, "cat": true, "sed": true, "awk": true, "tar": true, "zip": true,
	"npm": true, "pip": true, "uv": true, "go": true, "js": true, "ts": true,
	"py": true, "rs": true, "md": true, "sh": true, "ok": true, "no": true,
	"to": true, "do": true, "so": true, "in": true, "on": true, "of": true,
	"is": true, "it": true, "at": true, "by": true, "as": true, "be": true,
	"or": true, "an": true, "if": true, "me": true, "my": true, "up": true,
	"us": true, "we": true, "he": true, "am": true,
	"yes": true, "hi": true, "hey": true, "bye": true, "test": true, "true": true,
	"false": true, "null": true, "none": true, "json": true, "yaml": true, "html": true,
	"http": true, "https": true, "sudo": true, "grep": true, "find": true, "curl": true,
	"echo": true, "exit": true, "kill": true, "open": true, "save": true, "read": true,
	"edit": true, "list": true, "help": true, "info": true, "done": true, "todo": true,
	"file": true, "path": true, "line": true, "code": true, "main": true, "func": true,
	"type": true, "name": true, "data": true, "time": true, "work": true, "user": true,
	"home": true, "root": true, "port": true, "host": true, "node": true, "brew": true,
	"s3": true, "v2": true, "v3": true, "v4": true, "k8s": true, "i18n": true,
	"a4": true, "h2": true, "h3": true, "f1": true, "f2": true, "f3": true,
	"404": true, "500": true, "200": true, "301": true, "302": true,
	"claude": true, "codex": true, "swift": true, "rust": true, "python": true,
	"macos": true, "linux": true, "windows": true, "docker": true, "github": true,
	"gemini": true, "openai": true, "google": true, "apple": true, "golang": true,
	"wasm": true, "hook": true, "hooks": true, "bash": true, "zsh": true, "tmux": true,
}

func isToneKey(b byte) bool {
	_, ok := tones[b]
	return ok
}

func isInitialKey(b byte) bool {
	_, ok := initials[b]
	return ok
}

func isMedialKey(b byte) bool {
	_, ok := medials[b]
	return ok
}

func isFinalKey(b byte) bool {
	_, ok := finals[b]
	return ok
}

// isValidPhonology checks basic Mandarin Bopomofo combination constraints
// to reduce false positives on random ASCII strings.
func isValidPhonology(ini, med, fin byte) bool {
	if ini == 0 && med == 0 && fin == 0 {
		return false
	}
	// 'ㄦ' (-) stands alone without initial or medial.
	if fin == '-' && (ini != 0 || med != 0) {
		return false
	}
	// Initials ㄐ(r) ㄑ(f) ㄒ(v) must pair with ㄧ(u) or ㄩ(m).
	if ini == 'r' || ini == 'f' || ini == 'v' {
		if med != 'u' && med != 'm' {
			return false
		}
	}
	// Initials ㄅㄆㄇㄈㄉㄊㄋㄌㄍㄎㄏㄓㄔㄕㄖㄗㄘㄙ constraints with ㄩ(m):
	// Only ㄋ(s) and ㄌ(x) can take ㄩ(m) among non-palatals.
	if med == 'm' && ini != 0 && ini != 'r' && ini != 'f' && ini != 'v' && ini != 's' && ini != 'x' {
		return false
	}
	// ㄓㄔㄕㄖㄗㄘㄙ cannot take ㄧ(u) directly in standard Mandarin.
	if med == 'u' {
		switch ini {
		case '5', 't', 'g', 'b', 'y', 'h', 'n':
			return false
		}
	}
	// ㄈ(z) only pairs with specific finals/medial ㄨ(j).
	if ini == 'z' && med == 'u' {
		return false
	}
	// Labials (ㄅㄆㄇㄈ) never take medial ㄨ together with another final (e.g. no ㄅㄨㄤ).
	if (ini == '1' || ini == 'q' || ini == 'a' || ini == 'z') && med == 'j' && fin != 0 {
		return false
	}
	// Bare initials alone without medial or final are only valid for retroflex/sibilants
	// (ㄓㄔㄕㄖㄗㄘㄙ) and ㄧㄨㄩ when standing alone as syllables.
	if ini != 0 && med == 0 && fin == 0 {
		switch ini {
		case '5', 't', 'g', 'b', 'y', 'h', 'n':
			return true
		default:
			return false
		}
	}
	return true
}

// hasDaqianCue reports whether a token contains strong Daqian typing markers
// (tone digits, digit initials, or punctuation finals). Only tokens with such cues
// enable permissive 1st-tone run-on and unordered-key parsing, preventing ordinary
// English words like "model" or "good." from being shredded into fake syllables.
func hasDaqianCue(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '1', '2', '3', '4', '5', '6', '7', '8', '9', '0', ';', ',', '/':
			return true
		case '.':
			if i < len(s)-1 {
				return true
			}
		}
	}
	return false
}

// parseSyllables partitions a lowercased Daqian token (without spaces)
// into legal Bopomofo syllables using backtracking DP.
// For tokens with Daqian cues it allows:
//  1. 1st-tone syllables with no trailing space directly before the next syllable (e.g. "1;ji3")
//  2. Out-of-order initial/medial/final keys within the same syllable (e.g. "uv84" == "vu84" ㄒㄧㄚˋ)
func parseSyllables(s string) ([]Syllable, bool) {
	if s == "" {
		return nil, false
	}
	permissive := hasDaqianCue(s)
	n := len(s)
	failed := make([]bool, n+1)

	var dfs func(pos int) ([]Syllable, bool)
	dfs = func(pos int) ([]Syllable, bool) {
		if pos == n {
			return nil, true
		}
		if failed[pos] {
			return nil, false
		}
		maxBody := 3
		if n-pos < maxBody {
			maxBody = n - pos
		}
		for bodyLen := maxBody; bodyLen >= 1; bodyLen-- {
			var ini, med, fin byte
			valid := true
			if permissive {
				for k := pos; k < pos+bodyLen; k++ {
					c := s[k]
					if isInitialKey(c) && ini == 0 {
						ini = c
					} else if isMedialKey(c) && med == 0 {
						med = c
					} else if isFinalKey(c) && fin == 0 {
						fin = c
					} else {
						valid = false
						break
					}
				}
			} else {
				stage := 0
				for k := pos; k < pos+bodyLen; k++ {
					c := s[k]
					if isInitialKey(c) && stage == 0 {
						ini = c
						stage = 1
					} else if isMedialKey(c) && stage <= 1 {
						med = c
						stage = 2
					} else if isFinalKey(c) && stage <= 2 {
						fin = c
						stage = 3
					} else {
						valid = false
						break
					}
				}
			}
			if !valid || !isValidPhonology(ini, med, fin) {
				continue
			}

			var canon strings.Builder
			var zh strings.Builder
			if ini != 0 {
				canon.WriteByte(ini)
				zh.WriteString(initials[ini])
			}
			if med != 0 {
				canon.WriteByte(med)
				zh.WriteString(medials[med])
			}
			if fin != 0 {
				canon.WriteByte(fin)
				zh.WriteString(finals[fin])
			}

			next := pos + bodyLen
			if next < n && s[next] != ' ' && isToneKey(s[next]) {
				canonTone := canon.String() + string(s[next])
				if rest, ok := dfs(next + 1); ok {
					syl := Syllable{
						Raw:    canonTone,
						Zhuyin: zh.String() + tones[s[next]],
						Tone:   s[next],
						HasEnd: true,
					}
					return append([]Syllable{syl}, rest...), true
				}
			}

			if next == n {
				syl := Syllable{
					Raw:    canon.String(),
					Zhuyin: zh.String(),
					Tone:   ' ',
					HasEnd: false,
				}
				return []Syllable{syl}, true
			}
			if permissive {
				if rest, ok := dfs(next); ok {
					syl := Syllable{
						Raw:    canon.String(),
						Zhuyin: zh.String(),
						Tone:   ' ',
						HasEnd: false,
					}
					return append([]Syllable{syl}, rest...), true
				}
			}
		}
		failed[pos] = true
		return nil, false
	}

	out, ok := dfs(0)
	if !ok || len(out) == 0 {
		return nil, false
	}
	return out, true
}

// shouldSkipToken checks if a token looks like code, path, URL, hash, or common word.
func shouldSkipToken(raw string) bool {
	if raw == "" {
		return true
	}
	low := strings.ToLower(raw)
	if commonWords[low] {
		return true
	}
	if allDigitRE.MatchString(raw) || hexRE.MatchString(raw) || versionRE.MatchString(raw) {
		return true
	}
	// Skip tokens containing '/' when they look like paths (e.g. a/b/c or leading / or ./).
	// Note: in Daqian, '/' is ㄥ, so something like "g/4" (ㄕㄥˋ) is valid, whereas
	// "src/main" or "/tmp" has path characteristics.
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, "../") {
		return true
	}
	// Skip CLI flags like "-la", "-m", "--hook".
	if strings.HasPrefix(raw, "-") && len(raw) >= 2 {
		return true
	}
	if strings.Count(raw, "/") >= 2 {
		return true
	}
	// Skip tokens that look like file extensions or dotted domains (e.g. foo.py, a.com).
	if dot := strings.LastIndexByte(raw, '.'); dot > 0 && dot < len(raw)-1 {
		ext := low[dot+1:]
		switch ext {
		case "py", "go", "rs", "js", "ts", "tsx", "jsx", "json", "yaml", "yml",
			"md", "txt", "sh", "html", "css", "sql", "toml", "lock", "com", "org",
			"net", "io", "dev", "app", "tw", "exe", "dmg", "zip", "png", "jpg", "mp4":
			return true
		}
	}
	// Skip ALL-CAPS acronyms (e.g. HTTP, JSON, API).
	hasLetter := false
	allUpper := true
	for _, r := range raw {
		if unicode.IsLetter(r) {
			hasLetter = true
			if !unicode.IsUpper(r) {
				allUpper = false
				break
			}
		}
	}
	if hasLetter && allUpper && len(raw) >= 2 {
		return true
	}
	// Skip camelCase / PascalCase identifiers (e.g. myFunc, UserID).
	if hasLetter && len(raw) >= 3 {
		hasLower, hasUpperInside := false, false
		for idx, r := range raw {
			if unicode.IsLower(r) {
				hasLower = true
			} else if idx > 0 && unicode.IsUpper(r) {
				hasUpperInside = true
			}
		}
		if hasLower && hasUpperInside {
			return true
		}
	}
	return false
}

// buildMaskedRanges marks byte spans to ignore (code blocks, inline code, URLs).
func buildMaskedRanges(text string) []bool {
	masked := make([]bool, len(text))
	mark := func(re *regexp.Regexp) {
		for _, loc := range re.FindAllStringIndex(text, -1) {
			for i := loc[0]; i < loc[1]; i++ {
				masked[i] = true
			}
		}
	}
	mark(codeFenceRE)
	mark(inlineCodeRE)
	mark(urlRE)
	return masked
}

func isRangeMasked(masked []bool, start, end int) bool {
	for i := start; i < end; i++ {
		if masked[i] {
			return true
		}
	}
	return false
}

func scoreSyllables(syls []Syllable, raw string) float64 {
	if len(syls) == 0 {
		return 0
	}
	toneCount := 0
	hasPunctuation := false
	hasDigitInitial := false
	for _, syl := range syls {
		if syl.HasEnd {
			toneCount++
		}
		for i := 0; i < len(syl.Raw); i++ {
			c := syl.Raw[i]
			if c == ';' || c == ',' || c == '.' || c == '/' || c == '-' {
				hasPunctuation = true
			}
			if i == 0 && (c == '1' || c == '2' || c == '5') {
				hasDigitInitial = true
			}
		}
	}

	score := 0.35
	if toneCount > 0 {
		score += 0.35 * (float64(toneCount) / float64(len(syls)))
	}
	if len(syls) >= 2 {
		score += 0.2
	}
	if len(syls) >= 3 {
		score += 0.1
	}
	if hasPunctuation {
		score += 0.15
	}
	if hasDigitInitial {
		score += 0.15
	}
	// Strong penalty for single 2-char token with no tone marker (too ambiguous).
	if len(syls) == 1 && toneCount == 0 && len(raw) <= 2 {
		score -= 0.25
	}
	// Tighten single-syllable alphanumeric codes that accidentally match a
	// consonant/medial/final + tone digit (e.g. "x86", "ai3", "p3", "go4").
	// Keep single syllables with strong Daqian markers (punctuation final or digit initial, e.g. "g/4").
	if len(syls) == 1 && !hasPunctuation && !hasDigitInitial {
		score -= 0.15
	}
	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}
	return score
}

// Detect scans text and returns high-confidence garbled Daqian-Bopomofo matches.
// Adjacent valid tokens separated only by single spaces are merged when at least
// one has an explicit tone or there are 2+ syllables forming a phrase.
func Detect(text string, minConfidence float64) []Match {
	if text == "" {
		return nil
	}
	masked := buildMaskedRanges(text)
	locs := tokenRE.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return nil
	}

	type parsedToken struct {
		start int
		end   int
		raw   string
		syls  []Syllable
	}

	var parsed []parsedToken
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		if isRangeMasked(masked, start, end) {
			continue
		}
		raw := text[start:end]
		if digitSyllableRE.MatchString(raw) {
			// Usually a number. It is a syllable when it follows Daqian typing whose last
			// syllable has no tone key: the space before it is then that syllable's 1st tone.
			cue, next := false, start
			for k := len(parsed) - 1; k >= 0 && text[parsed[k].end:next] == " "; k-- {
				if k == len(parsed)-1 && parsed[k].syls[len(parsed[k].syls)-1].HasEnd {
					break
				}
				cue = cue || hasDaqianCue(parsed[k].raw)
				next = parsed[k].start
			}
			if !cue {
				continue
			}
		} else if shouldSkipToken(raw) {
			continue
		}
		syls, ok := parseSyllables(strings.ToLower(raw))
		if !ok {
			continue
		}
		parsed = append(parsed, parsedToken{
			start: start,
			end:   end,
			raw:   raw,
			syls:  syls,
		})
	}

	var matches []Match
	for i := 0; i < len(parsed); {
		j := i
		allSyls := append([]Syllable(nil), parsed[i].syls...)
		for j+1 < len(parsed) {
			gap := text[parsed[j].end:parsed[j+1].start]
			if gap == " " {
				j++
				allSyls = append(allSyls, parsed[j].syls...)
			} else {
				break
			}
		}

		start, end := parsed[i].start, parsed[j].end
		orig := text[start:end]
		conf := scoreSyllables(allSyls, orig)
		// Require at least one explicit tone mark OR a 3+ syllable phrase
		// OR strong Daqian markers (digit initial / punctuation final) to avoid false positives.
		hasTone := false
		for _, syl := range allSyls {
			if syl.HasEnd {
				hasTone = true
				break
			}
		}
		if conf >= minConfidence && (hasTone || len(allSyls) >= 3) {
			var zh []string
			for _, syl := range allSyls {
				zh = append(zh, syl.Zhuyin)
			}
			matches = append(matches, Match{
				Original:   orig,
				Zhuyin:     strings.Join(zh, " "),
				Pinyin:     syllablesToPinyin(allSyls),
				Syllables:  len(allSyls),
				Confidence: conf,
				Start:      start,
				End:        end,
			})
		}
		i = j + 1
	}
	return matches
}
