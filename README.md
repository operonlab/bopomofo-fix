<h1 align="center">bopomofo-fix</h1>

<p align="center"><b>忘記切輸入法打出來的英文亂碼，轉回看得懂的注音提示。</b></p>

<p align="center"><a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue"></a> <img alt="Go 1.24 or later" src="https://img.shields.io/badge/Go-1.24%2B-00add8"> <img alt="macOS Linux Windows" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-black"> <a href="https://github.com/operonlab/bopomofo-fix/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/operonlab/bopomofo-fix"></a></p>

忘記把鍵盤切回注音時，送出去的文字會變成 `fu/3jp4 vu04y94 ru32u03`。`bopomofo-fix` 是一支零外部依賴、跨平台的 Go 小工具：它用大千鍵位規則偵測這類字串，**不改動原文**，只在命中片段後面補一段括號注音提示（`（疑為注音：…）`），讓 AI 或人直接看懂發音。

## 為什麼需要它

- **保留原文，只補提示。** 永遠不覆蓋使用者輸入；就算偶爾碰到形似注音的短代號，也不會弄壞程式碼、指令或路徑。
- **對小模型特別有感。** 強模型（如 Claude Opus / Sonnet）通常能靠心算猜出常見整句，但小模型（如 Haiku 或本地 LLM）很容易直接忽略或讀不懂原始英文亂碼。
- **幫 AI 接上正確的後續檢索。** 多一層注音線索後，AI 先讀懂原意，接下來主動做的記憶搜尋或工具查詢就不會被錯字卡住。（若要讓「送出當下的自動記憶召回」也受益，需再將此層與音素修正引擎接在檢索管線前做正規化。）
- **單一執行檔、零依賴。** 只用 Go 標準函式庫，原生編譯 macOS / Linux / Windows，適合作為 CLI 或 AI Hook 執行檔。

## 安裝

### Homebrew（macOS / Linux）

```sh
brew install operonlab/tap/bopomofo-fix
```

### Go

```sh
go install github.com/operonlab/bopomofo-fix@latest
```

### 從原始碼建置

需要 Go 1.24+：

```sh
git clone https://github.com/operonlab/bopomofo-fix.git
cd bopomofo-fix
go build -o bopomofo-fix .
```

## 快速開始

```sh
# 一般文字
echo "幫我看一下 su3cl3 這個 1; ji3" | bopomofo-fix
# su3cl3 -> ㄋㄧˇㄏㄠˇ (conf=0.90, syl=2)
# 1; ji3 -> ㄅㄤㄨㄛˇ (conf=1.00, syl=2)

# JSON 輸出（start / end 為 UTF-8 byte offset）
echo "su3cl3 dk3u3" | bopomofo-fix --json
# [{"original":"su3cl3 dk3u3","zhuyin":"ㄋㄧˇㄏㄠˇㄎㄜˇㄧˇ","syllables":4,"confidence":1,"start":0,"end":12}]

# Hook 模式（stdin 讀 JSON，命中才吐出 additionalContext）
echo '{"prompt":"幫我修一下 ji3ul4 謝謝"}' | bopomofo-fix --hook
# {"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"偵測到疑似未切換注音輸入法：「幫我修一下 ji3ul4（疑為注音：ㄨㄛˇㄧㄠˋ） 謝謝」（保留原文，僅供語意判讀）"}}

# 加上 --pinyin 一併輸出數字聲調漢語拼音（方便對接 phonofix 或英文為主的小模型）
echo "su3cl3 dk3u3" | bopomofo-fix --pinyin
# su3cl3 dk3u3 -> ㄋㄧˇㄏㄠˇㄎㄜˇㄧˇ [ni3 hao3 ke3 yi3] (conf=1.00, syl=4)
```

沒有命中時，`--hook` 會以結束碼 `0` 靜默退出，不輸出任何雜訊。

| 參數 | 預設值 | 用途 |
|---|---|---|
| `--hook` | `false` | 讀取 `UserPromptSubmit` JSON，命中時輸出 `additionalContext` |
| `--json` | `false` | 以 JSON 陣列輸出所有命中結果 |
| `--pinyin` | `false` | 一併輸出數字聲調漢語拼音（如 `ni3 hao3`） |
| `--min-conf` | `0.70` | 信心分數門檻（`0.0`–`1.0`） |
| `--version` | `false` | 顯示版本號 |

## 接進 AI CLI 的 Hook

最簡單的方式是用 `init` 子命令自動偵測並選擇要設定的 CLI：

```sh
bopomofo-fix init                     # 互動式多選（自動標出本機偵測到的 CLI）
bopomofo-fix init --list              # 列出所有支援的 CLI 與偵測狀態
bopomofo-fix init --cli claude        # 直接寫入指定 CLI（支援逗號分隔或 all）
bopomofo-fix init --cli claude --pinyin  # 註冊時一併開啟拼音提示
bopomofo-fix init --cli claude --dry-run # 預覽變更，不寫檔
bopomofo-fix init --cli claude --uninstall # 只移除 bopomofo-fix 自己加的項目
```

各家 AI CLI 的支援層級：

| CLI | 設定位置 | `init` 行為 | 狀態 |
|---|---|---|---|
| **Claude Code** (`claude` / `cc`) | `~/.claude/settings.json` | 自動合併 `hooks.UserPromptSubmit`（去重、保留原有 hook） | ✅ 實測 |
| **Codex CLI** (`codex`) | `~/.codex/hooks.json` | 自動合併並提醒開啟 `features.hooks = true` 與 `/hooks` 信任 | 🧪 格式支援 |
| **Qwen Code** (`qwen`) | `~/.qwen/settings.json` | 自動合併 `hooks.UserPromptSubmit` | 🧪 格式支援 |
| **GitHub Copilot CLI** (`copilot`) | `~/.copilot/settings.json` | 自動合併 `hooks.UserPromptSubmit` | 🧪 格式支援 |
| **Grok CLI** (`grok`) | `~/.grok/hooks/bopomofo-fix.json` | 建立獨立 hook 設定檔 | 🧪 格式支援 |
| **Antigravity CLI** (`agy`) | `~/.gemini/antigravity-cli/hooks.json` | 印出設定指引（視版本是否支援 `UserPromptSubmit`） | 📋 指引 |
| **OpenCode** (`opencode`) | `~/.config/opencode/plugins` | 印出 JS 外掛轉接指引 | 📋 指引 |
| **Hermes Agent** (`hermes`) | `~/.hermes/config.yaml` | 印出 YAML 段落與 allowlist 指引 | 📋 指引 |
| **Kimi Code** (`kimi`) | `~/.kimi-code/config.toml` | 印出 TOML 段落指引 | 📋 指引 |
| **[hook-observatory](https://github.com/operonlab/hook-observatory)** | `config.yaml` | 已內建為 `bopomofo_fix` 模組，可熱拔插開關 | ✅ 實測 |

### Claude Code 設定範例

將以下段落合併進 `~/.claude/settings.json`（路徑請換成實際安裝位置，例如 `which bopomofo-fix` 的輸出）：

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "bopomofo-fix --hook",
            "timeout": 5
          }
        ]
      }
    ]
  }
}
```

> **macOS 提示**：若自行編譯覆蓋 live hook 執行檔，建議先複製到 `.new`、做 ad-hoc 簽章（`codesign --force --sign - --identifier operonlab.bopomofo-fix`），再原子 `mv` 替換，避免 Gatekeeper 攔截。

## 偵測與防誤判

| 關卡 | 做法 |
|---|---|
| 忽略區間 | 跳過 fenced code block、行內 `` `code` ``、URL |
| 詞元預濾 | 跳過純數字、hex hash、版本號、路徑、常見副檔名／網域、全大寫縮寫、駝峰命名與常見英文／開發短詞（含 `to`、`in`、`on`、`s3`、`v2` 等） |
| 大千音韻驗證 | 整串必須能完整切成合法的「聲母 → 介音 → 韻母 → 聲調（空白 / `3` / `4` / `6` / `7`）」 |
| 單音節收緊 | 單音節英數代號（如 `x86`、`ai3`、`p3`、`go4`）會扣分，除非含明確大千特徵（標點韻母或數字聲母，如 `g/4`） |
| 視窗截短 | 長句只擷取命中詞前後各 10 個字元（UTF-8 安全切片），避免重複貼整段 prompt |

## A/B 實測結果

以隔離條件 `claude -p --no-session-persistence --tools "" --setting-sources ""`（停用工具與記憶召回，比較純原句 vs. 原句＋內聯括號提示）進行小樣本實測：

### Claude 預設模型

| 目標句 | 原始輸入 | 無提示 | 有提示 |
|---|---|---|---|
| 請問現在幾點 | `fu/3jp4 vu04y94 ru32u03` | 答對（3.9s） | 答對（3.9s） |
| 我忘記切輸入法了 | `ji3 j;4ru4 fu,4 gj bj4z83xk7` | 答對（4.1s） | 答對（2.6s） |
| 幫我查一下明天的行程表 | `1; ji3 t86 u vu84 au/6wu0 2k7 vu/6t/61ul3` | 答對（3.4s） | 答對（2.6s） |

### Claude Haiku

| 目標句 | 原始輸入 | 無提示 | 有提示 |
|---|---|---|---|
| 請問現在幾點 | `fu/3jp4 vu04y94 ru32u03` | 答對（6.5s） | 答對（4.8s） |
| 我忘記切輸入法了 | `ji3 j;4ru4 fu,4 gj bj4z83xk7` | 沒解碼（4.2s） | 解讀成功（6.2s） |
| 幫我查一下明天的行程表 | `1; ji3 t86 u vu84 au/6wu0 2k7 vu/6t/61ul3` | 沒解碼（4.6s） | 答對（7.7s） |
| 測試環境 | `hk4g4 cj06ru/4` | 沒解碼（2.8s） | 答對（5.8s） |

- **強模型**：3/3 自己就讀得懂，提示主要省下約 0.8–1.5 秒的解碼時間。
- **Haiku**：**有提示 4/4，無提示 1/4。**

> **限制註記**：這是小樣本 smoke 測試（每組 3–4 句），不是大規模基準測試。Haiku 那輪的兩組回覆皆出現環境殘留提示（提及無法執行測試腳本），兩組在完全相同條件下對照。第 3 句的提示僅涵蓋到 `2k7`，漏掉後段 `vu/6t/61ul3`，模型仍據前半提示還原整句。

## 限制與互補工具

- 目前僅支援**大千（標準）**注音鍵盤配置。
- 一聲沒打空白直接緊接下一個音節時，可能切分不出來。
- 只輸出注音符號，不自行猜中文字；同音選字交給 AI 或人類依上下文判讀。
- 語音辨識（ASR）的同音錯字與專有名詞修正，可搭配音素層級引擎 [phonofix](https://github.com/JonesHong/phonofix)。

## 開發

```sh
go test -v ./...
go vet ./...
```

## 授權

[MIT](LICENSE)
