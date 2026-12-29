# bopomofo-fix

[English](README.md) | [繁體中文](README.zh-TW.md)

輕量、零外部依賴、跨平台的 Go CLI 與 AI Hook 工具。專門偵測忘記切換輸入法時，以英文鍵盤誤打的**大千標準注音**字串（例如 `su3cl3` → `ㄋㄧˇㄏㄠˇ`），並以**不覆蓋原文**的方式輸出內聯括號提示。

## 為什麼需要它

打繁體中文注音時忘記切輸入法，常會送出像 `fu/3jp4 vu04y94 ru32u03` 這樣的 ASCII 亂碼：

- **強模型**：雖然常能慢慢心算鍵位猜出來，但附上精準注音能省下推理時間，並降低短詞或專有名詞誤解的機率。
- **小模型／本地模型**：往往會直接忽略或無法解碼原始英文亂碼；加上注音提示後辨識率會顯著提升。
- **非破壞性設計**：永遠保留原文。在 Claude Code 的 `UserPromptSubmit` hook 裡僅透過 `additionalContext` 附加短片段視窗（例如 `…su3cl3（疑為注音：ㄋㄧˇㄏㄠˇ）…`），即使偶爾誤判也不會弄壞程式碼、路徑或指令。

## 特色

- **零外部依賴**：只用 Go 標準函式庫。
- **跨平台**：原生編譯 macOS / Linux / Windows。
- **大千音節切分與音韻驗證**：檢查完整的「聲母 → 介音 → 韻母 → 聲調」結構與基本華語音韻組合限制。
- **誤判防護**：
  - 遮罩 fenced code block、行內 code、URL。
  - 跳過路徑、hex hash、版本號、常見副檔名／網域、全大寫縮寫、駝峰命名、常見英文／開發詞彙。
  - 收緊單音節英數代號（例如 `x86`、`ai3`、`p3`、`do3`、`go4`、`to4`），除非帶有明確大千鍵位特徵（標點韻母或數字聲母，如 `g/4`）。
- **內聯片段視窗**：長句自動截取命中詞前後各 10 個字元（UTF-8 安全切片），避免重複貼整段 prompt 浪費 token。
- **三種模式**：純文字 CLI、`--json`、`--hook`（Claude Code `UserPromptSubmit`）。

## 安裝

```bash
go install github.com/operonlab/bopomofo-fix@latest
```

或從原始碼編譯：

```bash
git clone https://github.com/operonlab/bopomofo-fix.git
cd bopomofo-fix
go build -o bopomofo-fix .
```

## 用法

```bash
# 一般文字
echo "幫我看一下 su3cl3 這個 1; ji3" | bopomofo-fix

# JSON 輸出（start/end 為 UTF-8 byte offset）
echo "su3cl3 dk3u3" | bopomofo-fix --json

# Claude Code UserPromptSubmit hook 模式
echo '{"prompt":"幫我修一下 ji3ul4 謝謝"}' | bopomofo-fix --hook
```

未命中時，`--hook` 會以結束碼 `0` 靜默退出，不輸出任何雜訊。

## 測試

```bash
go test -v ./...
```

## A/B 實測結果（`claude -p`）

以隔離條件 `claude -p --no-session-persistence --tools "" --setting-sources ""`（停用工具與記憶召回，比較純原句 vs. 原句＋`bopomofo-fix` 內聯括號提示）實測：

### 強模型（Claude 預設）

| 目標句 | 原始輸入 | OFF（無提示） | ON（含內聯提示） |
|---|---|---|---|
| 請問現在幾點 | `fu/3jp4 vu04y94 ru32u03` | 答對（3.9s） | 答對（3.9s） |
| 我忘記切輸入法了 | `ji3 j;4ru4 fu,4 gj bj4z83xk7` | 答對（4.1s） | 答對（2.6s） |
| 幫我查一下明天的行程表 | `1; ji3 t86 u vu84 au/6wu0 2k7 vu/6t/61ul3` | 答對（3.4s） | 答對（2.6s） |

**結論：** 強模型對常見整句本身就能 3/3 自行解碼；提示的主要效益是省下約 0.8–1.5 秒的心算時間。

### 小模型（Claude Haiku）

| 目標句 | 原始輸入 | OFF（無提示） | ON（含內聯提示） |
|---|---|---|---|
| 請問現在幾點 | `fu/3jp4 vu04y94 ru32u03` | 答對（6.5s） | 答對（4.8s） |
| 我忘記切輸入法了 | `ji3 j;4ru4 fu,4 gj bj4z83xk7` | 沒解碼（4.2s） | 解讀成功（6.2s） |
| 幫我查一下明天的行程表 | `1; ji3 t86 u vu84 au/6wu0 2k7 vu/6t/61ul3` | 沒解碼（4.6s） | 答對（7.7s） |
| 測試環境 | `hk4g4 cj06ru/4` | 沒解碼（2.8s） | 答對（5.8s） |

**結論：** **有提示 4/4 全中，無提示僅 1/4。** 在較小模型上，附上精準注音能顯著避免誤讀或忽略。

> **測試說明與限制：** 此為小樣本 smoke A/B（每組 3–4 句），非大規模基準測試。Haiku 那輪的 ON 與 OFF 回覆皆出現環境殘留提示（提及無法執行測試腳本），兩組在完全相同條件下對照。第 3 句的提示僅涵蓋到 `2k7`，漏掉後段 `vu/6t/61ul3`，但模型仍據前半提示還原整句。

## 互補工具

- `bopomofo-fix` 處理**忘記切輸入法的鍵位還原**。
- 語音辨識（ASR）同音錯字與專有名詞標準化，可搭配音素層級引擎 [phonofix](https://github.com/JonesHong/phonofix)。

## 授權

MIT — 詳見 [LICENSE](LICENSE)。
