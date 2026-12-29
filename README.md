# bopomofo-fix

[English](README.md) | [繁體中文](README.zh-TW.md)

A lightweight, zero-dependency, cross-platform Go CLI and AI hook that detects
accidental **Daqian Bopomofo (Zhuyin)** text typed while the keyboard was left
in English mode (for example, `su3cl3` → `ㄋㄧˇㄏㄠˇ`), and emits a
**non-destructive** hint while preserving the original input.

## Why

When typing Traditional Chinese with a Bopomofo keyboard layout, forgetting to
switch input methods produces ASCII strings like `fu/3jp4 vu04y94 ru32u03`.

- **Strong frontier models** can often decode these slowly by reasoning over
  the keyboard layout; attaching the exact Zhuyin reading saves decoding effort
  and avoids misreads on short words or proper nouns.
- **Smaller / local models** often ignore or fail to decode raw keyboard-layout
  ASCII entirely unless the Zhuyin reading is supplied alongside the original
  text.
- **Non-destructive by design**: the original text is never rewritten. When
  used as a Claude Code `UserPromptSubmit` hook, it appends a compact inline
  context snippet (`…su3cl3（疑為注音：ㄋㄧˇㄏㄠˇ）…`) so even an occasional false
  positive never breaks code, paths, or commands.

## Features

- **Zero external dependencies** — pure Go standard library.
- **Cross-platform** — compiles natively for macOS, Linux, and Windows.
- **Daqian layout phonology checks** — validates full syllable structure
  (`initial → medial → final → tone`) and basic Mandarin combination rules.
- **False-positive guards** — masks fenced code blocks, inline code, and URLs;
  skips paths, hex hashes, version strings, file extensions/domains, ALL-CAPS
  acronyms, camelCase identifiers, common English/dev tokens, and ambiguous
  single-syllable alphanumeric codes (e.g., `x86`, `ai3`, `p3`, `do3`, `go4`,
  `to4`) unless they carry strong Daqian markers (punctuation finals or digit
  initials like `g/4`).
- **Inline context-window hints** — trims long prompts to ±10 runes around each
  match with UTF-8-safe slicing to keep hook context compact.
- **Three modes** — plain text CLI, `--json` output, and `--hook` mode for
  Claude Code `UserPromptSubmit`.

## Install

```bash
go install github.com/operonlab/bopomofo-fix@latest
```

Or build from source:

```bash
git clone https://github.com/operonlab/bopomofo-fix.git
cd bopomofo-fix
go build -o bopomofo-fix .
```

Cross-compile examples:

```bash
GOOS=linux GOARCH=amd64 go build -o bopomofo-fix-linux-amd64 .
GOOS=windows GOARCH=amd64 go build -o bopomofo-fix.exe .
```

## Usage

### Plain CLI

```bash
echo "幫我看一下 su3cl3 這個 1; ji3" | bopomofo-fix
# su3cl3 -> ㄋㄧˇㄏㄠˇ (conf=0.90, syl=2)
# 1; ji3 -> ㄅㄤㄨㄛˇ (conf=1.00, syl=2)
```

### JSON mode

```bash
echo "su3cl3 dk3u3" | bopomofo-fix --json
# [{"original":"su3cl3 dk3u3","zhuyin":"ㄋㄧˇㄏㄠˇㄎㄜˇㄧˇ","syllables":4,"confidence":1,"start":0,"end":12}]
```

### Claude Code `UserPromptSubmit` hook mode

```bash
echo '{"prompt":"幫我修一下 ji3ul4 謝謝"}' | bopomofo-fix --hook
# {"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"偵測到疑似未切換注音輸入法：「幫我修一下 ji3ul4（疑為注音：ㄨㄛˇㄧㄠˋ） 謝謝」（保留原文，僅供語意判讀）"}}
```

When nothing matches, `--hook` exits `0` with empty stdout.

Add to your Claude Code `settings.json`:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/bopomofo-fix --hook",
            "timeout": 5
          }
        ]
      }
    ]
  }
}
```

> On macOS, when deploying a compiled binary to a live hook path, perform a
> staged install with ad-hoc codesign (`codesign --force --sign - --identifier
> operonlab.bopomofo-fix`) and atomic `mv` to avoid Gatekeeper SIGKILL.

### Flags

| Flag | Default | Description |
|---|---|---|
| `--hook` | `false` | Read Claude Code `UserPromptSubmit` JSON from stdin and emit `additionalContext` on match |
| `--json` | `false` | Emit matches as a JSON array (`start`/`end` are UTF-8 byte offsets) |
| `--min-conf` | `0.70` | Minimum confidence threshold (`0.0`–`1.0`) |

## Complementary Tool

- `bopomofo-fix` recovers **keyboard-layout typing slips** (English keys typed
  under a Bopomofo layout).
- For **ASR / homophone proper-noun correction** (phoneme-level similarity),
  pair it with a dedicated phonetic substitution engine such as
  [phonofix](https://github.com/JonesHong/phonofix).

## Limitations

- Currently supports the **Daqian (standard)** Taiwanese Bopomofo layout only.
- First-tone syllables typed *without* a trailing space immediately before
  another syllable may not be segmented cleanly.
- Outputs Zhuyin symbols rather than guessing Han characters; downstream AI or
  human readers resolve homophones using context.

## Development

```bash
go test -v ./...
```

## License

MIT — see [LICENSE](LICENSE).
