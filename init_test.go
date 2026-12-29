package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestApplyJSONHookMergeIdempotentUninstall(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	// Seed with unrelated settings and an existing hook.
	seed := `{
  "theme": "dark",
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {"type": "command", "command": "/usr/local/bin/other-hook", "timeout": 10}
        ]
      }
    ]
  }
}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}

	// First install.
	if _, err := applyJSONHook(path, "UserPromptSubmit", "/opt/homebrew/bin/bopomofo-fix --hook --pinyin", false, false); err != nil {
		t.Fatal(err)
	}
	// Re-run should stay deduplicated (idempotent).
	if _, err := applyJSONHook(path, "UserPromptSubmit", "/opt/homebrew/bin/bopomofo-fix --hook --pinyin", false, false); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Count(text, "bopomofo-fix --hook --pinyin") != 1 {
		t.Fatalf("expected exactly 1 bopomofo-fix entry, got:\n%s", text)
	}
	if !strings.Contains(text, "/usr/local/bin/other-hook") || !strings.Contains(text, `"theme": "dark"`) {
		t.Fatalf("unrelated settings or hooks were lost:\n%s", text)
	}

	// Uninstall should remove only our hook.
	if _, err := applyJSONHook(path, "UserPromptSubmit", "", true, false); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	text = string(raw)
	if strings.Contains(text, "bopomofo-fix") {
		t.Fatalf("expected bopomofo-fix removed, got:\n%s", text)
	}
	if !strings.Contains(text, "/usr/local/bin/other-hook") {
		t.Fatalf("expected other-hook preserved, got:\n%s", text)
	}
}

func TestParseSelection(t *testing.T) {
	got, err := parseSelection("1, 3,1", 5)
	if err != nil || !reflect.DeepEqual(got, []int{0, 2}) {
		t.Fatalf("got %v, err=%v", got, err)
	}
	got, err = parseSelection("all", 3)
	if err != nil || !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Fatalf("got %v, err=%v", got, err)
	}
	if _, err := parseSelection("9", 3); err == nil {
		t.Fatalf("expected error for out-of-range selection")
	}
}
