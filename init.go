package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type cliTarget struct {
	ID         string
	Name       string
	ConfigRel  string // relative to HOME
	DetectBins []string
	Mode       string // "json-merge", "grok-file", or "snippet"
	EventKey   string // JSON hooks.<EventKey>
}

var cliTargets = []cliTarget{
	{
		ID:         "claude",
		Name:       "Claude Code",
		ConfigRel:  ".claude/settings.json",
		DetectBins: []string{"claude"},
		Mode:       "json-merge",
		EventKey:   "UserPromptSubmit",
	},
	{
		ID:         "codex",
		Name:       "Codex CLI",
		ConfigRel:  ".codex/hooks.json",
		DetectBins: []string{"codex"},
		Mode:       "json-merge",
		EventKey:   "UserPromptSubmit",
	},
	{
		ID:         "qwen",
		Name:       "Qwen Code",
		ConfigRel:  ".qwen/settings.json",
		DetectBins: []string{"qwen"},
		Mode:       "json-merge",
		EventKey:   "UserPromptSubmit",
	},
	{
		ID:         "copilot",
		Name:       "GitHub Copilot CLI",
		ConfigRel:  ".copilot/settings.json",
		DetectBins: []string{"copilot"},
		Mode:       "json-merge",
		EventKey:   "UserPromptSubmit",
	},
	{
		ID:         "grok",
		Name:       "Grok CLI",
		ConfigRel:  ".grok/hooks/bopomofo-fix.json",
		DetectBins: []string{"grok"},
		Mode:       "grok-file",
		EventKey:   "UserPromptSubmit",
	},
	{
		ID:         "agy",
		Name:       "Antigravity CLI (agy)",
		ConfigRel:  ".gemini/antigravity-cli/hooks.json",
		DetectBins: []string{"agy"},
		Mode:       "snippet",
	},
	{
		ID:         "opencode",
		Name:       "OpenCode",
		ConfigRel:  ".config/opencode/plugins",
		DetectBins: []string{"opencode"},
		Mode:       "snippet",
	},
	{
		ID:         "hermes",
		Name:       "Hermes Agent",
		ConfigRel:  ".hermes/config.yaml",
		DetectBins: []string{"hermes"},
		Mode:       "snippet",
	},
	{
		ID:         "kimi",
		Name:       "Kimi Code",
		ConfigRel:  ".kimi-code/config.toml",
		DetectBins: []string{"kimi", "kimi-code"},
		Mode:       "snippet",
	},
}

func findTarget(id string) (cliTarget, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "cc" || id == "claude-code" {
		id = "claude"
	}
	for _, t := range cliTargets {
		if t.ID == id {
			return t, true
		}
	}
	return cliTarget{}, false
}

func isTargetInstalled(home string, t cliTarget) bool {
	for _, bin := range t.DetectBins {
		if _, err := exec.LookPath(bin); err == nil {
			return true
		}
	}
	// Fall back to checking parent config directory existence.
	dir := filepath.Dir(filepath.Join(home, t.ConfigRel))
	if _, err := os.Stat(dir); err == nil {
		return true
	}
	return false
}

func buildHookCommand(binPath string, withPinyin bool) string {
	cmd := binPath + " --hook"
	if withPinyin {
		cmd += " --pinyin"
	}
	return cmd
}

func isOurHookCommand(cmd string) bool {
	return strings.Contains(cmd, "bopomofo-fix") && strings.Contains(cmd, "--hook")
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// applyJSONHook merges or removes our hook entry under hooks.<eventKey>
// while preserving all unrelated settings and existing hooks.
func applyJSONHook(path, eventKey, hookCmd string, uninstall, dryRun bool) (string, error) {
	root := map[string]any{}
	raw, err := os.ReadFile(path)
	if err == nil && len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &root); err != nil {
			return "", fmt.Errorf("parse %s: %w", path, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	hooksObj, _ := root["hooks"].(map[string]any)
	if hooksObj == nil {
		if uninstall {
			return "未找到既有設定，略過", nil
		}
		hooksObj = map[string]any{}
	}

	existing, _ := hooksObj[eventKey].([]any)
	filtered := make([]any, 0, len(existing))
	removed := 0
	for _, entry := range existing {
		m, ok := entry.(map[string]any)
		if !ok {
			filtered = append(filtered, entry)
			continue
		}
		inner, _ := m["hooks"].([]any)
		if len(inner) > 0 {
			keepInner := make([]any, 0, len(inner))
			for _, h := range inner {
				hm, ok := h.(map[string]any)
				if ok {
					if c, _ := hm["command"].(string); isOurHookCommand(c) {
						removed++
						continue
					}
				}
				keepInner = append(keepInner, h)
			}
			if len(keepInner) > 0 {
				m["hooks"] = keepInner
				filtered = append(filtered, m)
			}
			continue
		}
		filtered = append(filtered, entry)
	}

	if uninstall {
		if removed == 0 {
			return "未找到 bopomofo-fix 設定，略過", nil
		}
		if len(filtered) == 0 {
			delete(hooksObj, eventKey)
		} else {
			hooksObj[eventKey] = filtered
		}
		if len(hooksObj) == 0 {
			delete(root, "hooks")
		} else {
			root["hooks"] = hooksObj
		}
		if dryRun {
			return fmt.Sprintf("[dry-run] 將自 %s 移除 %d 筆 bopomofo-fix hook", path, removed), nil
		}
		out, err := json.MarshalIndent(root, "", "  ")
		if err != nil {
			return "", err
		}
		if err := writeFileAtomic(path, append(out, '\n')); err != nil {
			return "", err
		}
		return fmt.Sprintf("已自 %s 移除 bopomofo-fix hook", path), nil
	}

	filtered = append(filtered, map[string]any{
		"hooks": []any{
			map[string]any{
				"type":    "command",
				"command": hookCmd,
				"timeout": 5,
			},
		},
	})
	hooksObj[eventKey] = filtered
	root["hooks"] = hooksObj

	if dryRun {
		return fmt.Sprintf("[dry-run] 將寫入 %s → hooks.%s (%s)", path, eventKey, hookCmd), nil
	}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return "", err
	}
	if err := writeFileAtomic(path, append(out, '\n')); err != nil {
		return "", err
	}
	if removed > 0 {
		return fmt.Sprintf("已更新 %s → hooks.%s", path, eventKey), nil
	}
	return fmt.Sprintf("已寫入 %s → hooks.%s", path, eventKey), nil
}

func applyGrokFile(path, eventKey, hookCmd string, uninstall, dryRun bool) (string, error) {
	if uninstall {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return "未找到既有設定，略過", nil
		}
		if dryRun {
			return fmt.Sprintf("[dry-run] 將刪除 %s", path), nil
		}
		if err := os.Remove(path); err != nil {
			return "", err
		}
		return fmt.Sprintf("已移除 %s", path), nil
	}
	return applyJSONHook(path, eventKey, hookCmd, false, dryRun)
}

func targetSnippet(t cliTarget, binPath string, withPinyin bool) string {
	cmd := binPath + " --json"
	if withPinyin {
		cmd += " --pinyin"
	}
	switch t.ID {
	case "agy":
		return fmt.Sprintf(`Antigravity CLI (%s) 目前主要觸發工具/回合 hook；若你的版本支援 UserPromptSubmit，請在 hooks.json 加入：
  "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": %q, "timeout": 5 }] }]`, t.ConfigRel, buildHookCommand(binPath, withPinyin))
	case "opencode":
		return fmt.Sprintf(`OpenCode (%s) 需透過 JS 外掛轉接，在送出前呼叫：
  %s`, t.ConfigRel, cmd)
	case "hermes":
		return fmt.Sprintf(`Hermes Agent (%s) 需在 config.yaml 的 hooks 區段設定並加入 allowlist：
  指令：%s`, t.ConfigRel, cmd)
	case "kimi":
		return fmt.Sprintf(`Kimi Code (%s) 需在 config.toml 新增 [[hooks]] 區塊呼叫：
  %s`, t.ConfigRel, cmd)
	default:
		return fmt.Sprintf("請在 %s 設定呼叫：%s", t.ConfigRel, cmd)
	}
}

func resolveBinPath() string {
	if p, err := exec.LookPath("bopomofo-fix"); err == nil {
		return p
	}
	if exe, err := os.Executable(); err == nil {
		return exe
	}
	return "bopomofo-fix"
}

func parseSelection(input string, max int) ([]int, error) {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" || input == "q" || input == "quit" {
		return nil, nil
	}
	if input == "all" || input == "a" {
		idx := make([]int, max)
		for i := 0; i < max; i++ {
			idx[i] = i
		}
		return idx, nil
	}
	seen := map[int]bool{}
	var out []int
	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > max {
			return nil, fmt.Errorf("無效選項：%q（請輸入 1-%d、逗號分隔或 all）", part, max)
		}
		if !seen[n-1] {
			seen[n-1] = true
			out = append(out, n-1)
		}
	}
	return out, nil
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	cliFlag := fs.String("cli", "", "Comma-separated CLI IDs (e.g. claude,codex,qwen) or 'all'")
	listFlag := fs.Bool("list", false, "List supported CLIs and detection status")
	withPinyin := fs.Bool("pinyin", false, "Include --pinyin in the registered hook command")
	uninstall := fs.Bool("uninstall", false, "Remove bopomofo-fix hook entries from selected CLIs")
	dryRun := fs.Bool("dry-run", false, "Show what would change without writing files")
	_ = fs.Parse(args)

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bopomofo-fix init: cannot resolve home directory: %v\n", err)
		os.Exit(1)
	}

	if *listFlag {
		for i, t := range cliTargets {
			status := "未偵測到"
			if isTargetInstalled(home, t) {
				status = "已偵測"
			}
			kind := "自動寫入"
			if t.Mode == "snippet" {
				kind = "印出指引"
			}
			fmt.Printf("%d. %-9s %-24s [%s | %s] ~/%s\n", i+1, t.ID, t.Name, status, kind, t.ConfigRel)
		}
		return
	}

	var selected []cliTarget
	if *cliFlag != "" {
		if strings.EqualFold(strings.TrimSpace(*cliFlag), "all") {
			selected = append(selected, cliTargets...)
		} else {
			for _, id := range strings.Split(*cliFlag, ",") {
				t, ok := findTarget(id)
				if !ok {
					fmt.Fprintf(os.Stderr, "bopomofo-fix init: 未知的 CLI：%s（可用 --list 查看）\n", strings.TrimSpace(id))
					os.Exit(2)
				}
				selected = append(selected, t)
			}
		}
	} else {
		fmt.Println("選擇要設定的 AI CLI（可輸入編號如 1,2 或 all，直接 Enter 取消）：")
		for i, t := range cliTargets {
			mark := " "
			if isTargetInstalled(home, t) {
				mark = "*"
			}
			kind := "自動寫入"
			if t.Mode == "snippet" {
				kind = "印出指引"
			}
			fmt.Printf("  %d) [%s] %-24s (%s) ~/%s\n", i+1, mark, t.Name, kind, t.ConfigRel)
		}
		fmt.Println("  (* 表示在本機有偵測到)")
		fmt.Print("選項：")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return
		}
		idxs, err := parseSelection(scanner.Text(), len(cliTargets))
		if err != nil {
			fmt.Fprintf(os.Stderr, "bopomofo-fix init: %v\n", err)
			os.Exit(2)
		}
		for _, idx := range idxs {
			selected = append(selected, cliTargets[idx])
		}
	}

	if len(selected) == 0 {
		fmt.Println("已取消，未變更任何設定。")
		return
	}

	binPath := resolveBinPath()
	hookCmd := buildHookCommand(binPath, *withPinyin)
	for _, t := range selected {
		cfgPath := filepath.Join(home, t.ConfigRel)
		switch t.Mode {
		case "json-merge":
			msg, err := applyJSONHook(cfgPath, t.EventKey, hookCmd, *uninstall, *dryRun)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[%s] 失敗：%v\n", t.ID, err)
				continue
			}
			fmt.Printf("[%s] %s\n", t.ID, msg)
			if !*uninstall && t.ID == "codex" {
				fmt.Println("  提醒：Codex CLI 需開啟 features.hooks = true 並透過 /hooks 信任此 hook。")
			}
		case "grok-file":
			msg, err := applyGrokFile(cfgPath, t.EventKey, hookCmd, *uninstall, *dryRun)
			if err != nil {
				fmt.Fprintf(os.Stderr, "[%s] 失敗：%v\n", t.ID, err)
				continue
			}
			fmt.Printf("[%s] %s\n", t.ID, msg)
		case "snippet":
			if *uninstall {
				fmt.Printf("[%s] 此工具為手動設定，請自行移除 ~/%s 內相關項目。\n", t.ID, t.ConfigRel)
			} else {
				fmt.Printf("[%s] %s\n", t.ID, targetSnippet(t, binPath, *withPinyin))
			}
		}
	}
}
