package main

import "strings"

var (
	pinyinInitials = map[byte]string{
		'1': "b", 'q': "p", 'a': "m", 'z': "f",
		'2': "d", 'w': "t", 's': "n", 'x': "l",
		'e': "g", 'd': "k", 'c': "h",
		'r': "j", 'f': "q", 'v': "x",
		'5': "zh", 't': "ch", 'g': "sh", 'b': "r",
		'y': "z", 'h': "c", 'n': "s",
	}

	toneDigits = map[byte]string{
		' ': "1",
		'6': "2",
		'3': "3",
		'4': "4",
		'7': "5",
	}
)

// syllableToPinyin converts a single validated Daqian Bopomofo syllable
// (initial + medial + final + tone key) into numbered Hanyu Pinyin (e.g. "ni3").
func syllableToPinyin(raw string) string {
	if raw == "" {
		return ""
	}
	var ini, med, fin byte
	tone := byte(' ')
	i := 0
	if i < len(raw) && isInitialKey(raw[i]) {
		ini = raw[i]
		i++
	}
	if i < len(raw) && isMedialKey(raw[i]) {
		med = raw[i]
		i++
	}
	if i < len(raw) && isFinalKey(raw[i]) {
		fin = raw[i]
		i++
	}
	if i < len(raw) && isToneKey(raw[i]) && raw[i] != ' ' {
		tone = raw[i]
	}

	// Build base final from (med, fin) in Hanyu Pinyin orthography.
	var body string
	switch {
	case fin == '-':
		body = "er"
	case ini != 0 && med == 0 && fin == 0:
		// Retroflex / sibilant standalone syllables: zhi, chi, shi, ri, zi, ci, si
		return pinyinInitials[ini] + "i" + toneDigits[tone]
	case med == 0 && fin != 0:
		switch fin {
		case '8':
			body = "a"
		case 'i':
			body = "o"
		case 'k':
			body = "e"
		case ',':
			body = "e"
		case '9':
			body = "ai"
		case 'o':
			body = "ei"
		case 'l':
			body = "ao"
		case '.':
			body = "ou"
		case '0':
			body = "an"
		case 'p':
			body = "en"
		case ';':
			body = "ang"
		case '/':
			body = "eng"
		}
	case med == 'u': // ㄧ
		switch fin {
		case 0:
			body = "i"
		case '8':
			body = "ia"
		case 'i':
			body = "io"
		case 'k', ',':
			body = "ie"
		case '9':
			body = "iai"
		case 'l':
			body = "iao"
		case '.':
			if ini != 0 {
				body = "iu"
			} else {
				body = "you"
			}
		case '0':
			body = "ian"
		case 'p':
			body = "in"
		case ';':
			body = "iang"
		case '/':
			body = "ing"
		}
		if ini == 0 {
			switch body {
			case "i":
				body = "yi"
			case "in":
				body = "yin"
			case "ing":
				body = "ying"
			case "you":
				// already normalized
			default:
				body = "y" + body[1:]
			}
		}
	case med == 'j': // ㄨ
		switch fin {
		case 0:
			body = "u"
		case '8':
			body = "ua"
		case 'i':
			body = "uo"
		case '9':
			body = "uai"
		case 'o':
			if ini != 0 {
				body = "ui"
			} else {
				body = "wei"
			}
		case '0':
			body = "uan"
		case 'p':
			if ini != 0 {
				body = "un"
			} else {
				body = "wen"
			}
		case ';':
			body = "uang"
		case '/':
			if ini != 0 {
				body = "ong"
			} else {
				body = "weng"
			}
		}
		if ini == 0 {
			switch body {
			case "u":
				body = "wu"
			case "wei", "wen", "weng":
				// already normalized
			default:
				body = "w" + body[1:]
			}
		}
	case med == 'm': // ㄩ
		palatalOrZero := ini == 0 || ini == 'r' || ini == 'f' || ini == 'v'
		switch fin {
		case 0:
			if palatalOrZero {
				body = "u"
			} else {
				body = "ü"
			}
		case ',', 'k':
			if palatalOrZero {
				body = "ue"
			} else {
				body = "üe"
			}
		case '0':
			body = "uan"
		case 'p':
			body = "un"
		case '/':
			body = "iong"
		}
		if ini == 0 {
			body = "y" + body
		}
	}

	prefix := ""
	if ini != 0 {
		prefix = pinyinInitials[ini]
	}
	return prefix + body + toneDigits[tone]
}

// syllablesToPinyin joins converted numbered Pinyin syllables with single spaces.
func syllablesToPinyin(syls []Syllable) string {
	parts := make([]string, 0, len(syls))
	for _, s := range syls {
		parts = append(parts, syllableToPinyin(s.Raw))
	}
	return strings.Join(parts, " ")
}
