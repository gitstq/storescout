<div align="center">

# 🍊 StoreScout 應用程式商店偵察兵

**App Store 情報、降價與版本追蹤工具 —— 跨平台、零相依、完全不需要 Apple ID。**

🌐 **語系切換：** [English](../README.md) · [简体中文](README.zh-CN.md) · 繁體中文

[![CI](https://github.com/gitstq/storescout/actions/workflows/ci.yml/badge.svg)](https://github.com/gitstq/storescout/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](../LICENSE)
[![Go](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go&logoColor=white)](../go.mod)
[![Release](https://img.shields.io/github/v/release/gitstq/storescout?color=orange&label=Release)](https://github.com/gitstq/storescout/releases/latest)

</div>

---

## 📥 下載（v1.0.0）

每個 [Release](https://github.com/gitstq/storescout/releases/latest) 都附上隨開即用、完全不需要執行階段的執行檔：

| 平台 | 架構 | 下載 |
| --- | --- | --- |
| 🐧 Linux | x86_64（amd64） | [`storescout_1.0.0_linux_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz) |
| 🐧 Linux | ARM64 | [`storescout_1.0.0_linux_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_arm64.tar.gz) |
| 🍎 macOS | Intel（amd64） | [`storescout_1.0.0_darwin_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_amd64.tar.gz) |
| 🍎 macOS | Apple 晶片（arm64） | [`storescout_1.0.0_darwin_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_arm64.tar.gz) |
| 🪟 Windows | x86_64（amd64） | [`storescout_1.0.0_windows_amd64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_amd64.zip) |
| 🪟 Windows | ARM64 | [`storescout_1.0.0_windows_arm64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_arm64.zip) |

> 每個壓縮檔都附上 `SHA256SUMS.txt` 校驗清單，方便確認完整性。macOS 提醒：本程式未經 Apple 簽章，若被 Gatekeeper 擋下，可執行 `xattr -d com.apple.quarantine storescout` 解除隔離。

---

## 🎉 專案介紹

**StoreScout（應用程式商店偵察兵）** 把 Apple **公開的** iTunes 搜尋／查詢詮釋資料，變成一個快速、本地優先的命令列工作台，適合所有需要研究 iOS／iPadOS／macOS 應用程式的人：追蹤競品的開發者、比較各地區上架版本的測試工程師、尋找跨區差價的使用者，以及想用私密且可自動化的方式取代手動翻 App Store 的進階玩家。

### 解決了什麼痛點 🧩
- 現有 App Store 命令列工具多半著重於**需要登入的 IPA 下載**，得交出 Apple ID、雙重認證與鑰匙圈權限；但如果你只是想**查資料**，這不但多餘也有隱私疑慮。
- App Store 本身的**跨區比較**非常麻煩：170 多個店面的價格、版本與評分各自不同，想看全就得一直切換帳號地區。
- 想**長期盯著一支 App**、在它更新或降價的第一時間收到通知，向來缺少一個輕巧、可離線使用的方案。

### StoreScout 的差異化亮點 ✅
- 🔓 **不需要 Apple ID、不需登入、不碰 DRM**——只讀取 Apple 公開的詮釋資料端點。
- 🪶 **零第三方相依**——純 Go 標準函式庫實作，單一靜態執行檔約 3 MB。
- 🌍 **涵蓋 170+ 店面**——一道指令就能搜尋、查詢並比較本地化的價格、版本與評分。
- 🕰️ **本地優先的追蹤**——以只能追加的 JSONL 快照，在你自己的電腦沉澱出真實的版本／價格時間軸，絕不上傳。
- 🧮 **五種輸出格式**——對齊表格、JSON、CSV、Markdown，以及獨立可開啟的 HTML 報告。
- 🧰 **為自動化而生**——明確的結束碼、可排程的 `watch sync`、易於管線串接的 stdout。

> 💡 **靈感來源與原創性：** 專案靈感來自熱門 Go 工具 [`ipatool`](https://github.com/majd/ipatool)，它證明了「圍繞 App Store 打造命令列工具」的真實需求。StoreScout 刻意解決**不同的問題**（情報與追蹤，而非登入後下載安裝檔），從設計到實作皆完全自研，未包含任何第三方程式碼。

---

## ✨ 核心特性

- 🔎 **強大搜尋**：關鍵字檢索，支援用戶端分類、免費／付費篩選，以及 8 種排序（`relevance` 相關度、`rating` 評分、`popularity` 熱度、`price` 價格升降、`name` 名稱、`size` 大小、`updated` 更新時間）。
- 🪪 **豐富詳情**：支援數字 Track ID **或** Bundle ID 查詢，可單筆可批次；詳情卡涵蓋版本、大小、年齡分級、最低系統、支援語言、更新內容與簡介。
- 🌐 **多店面價格矩陣**：一次比較同一支 App 在 `us,cn,jp,gb,de,...` 等店面的價格，跨區差價一目瞭然。
- ⚖️ **並排比較**：多支 App 橫向比較，或單支 App 跨店面比較。
- ⭐ **支援 iPhone／iPad／Mac** 三種實體（`software`、`iPadSoftware`、`macSoftware`）。
- 📚 **內架構經線上校正的分類表**：`storescout genres` 內建 41 個 App Store 分類 ID，並於用戶端正確篩選（公開搜尋端點在帶關鍵字時會**默默忽略**伺服器端分類參數，StoreScout 已幫你補上這個坑）。
- 📡 **穩健的網路層**：對 429／5xx 指數退避重試、禮貌限速、TTL 回應快取，對 Apple 端點足夠友善。
- 💾 **觀察清單與快照**：`watch add/sync/diff/timeline` 可偵測**版本更新、降價／漲價、評分成長**。
- 🖥️ **HTML 報告**：依據一次搜尋或你的觀察清單，產生獨立的暗色儀表板網頁。
- 🧭 **貼心設定**：可持久化預設值（`config set country jp`），並支援 `STORESCOUT_HOME`、`STORESCOUT_API_BASE` 環境變數覆寫。
- 🈶 **中日韓寬度對齊**：即使 App 名稱含中／日／韓文字，表格依然整齊。

---

## 🚀 快速開始

### 環境需求
- Linux、macOS、Windows 任一系統即可；不需執行階段、不需安裝程式、不需任何網路帳號。
- 若要從原始碼建置，需要 **Go 1.22+**。

### 方式一：下載預編譯執行檔（推薦）
```bash
# 以 Linux x86_64 為例
curl -L -o storescout.tar.gz https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz
tar -xzf storescout.tar.gz
./storescout_1.0.0_linux_amd64/storescout version
```

### 方式二：用 Go 安裝
```bash
go install github.com/gitstq/storescout@latest
storescout version
```

### 方式三：從原始碼建置
```bash
git clone https://github.com/gitstq/storescout.git
cd storescout
make build          # 或：go build -o storescout .
./storescout help
```

### 30 秒上手
```bash
# 1）搜尋美區，依評分取前 5 名，表格輸出
storescout search "procreate" -c us -n 5 --sort rating

# 2）查看 App 詳情卡（Track ID 與 Bundle ID 皆可）
storescout lookup 479516143 -c us
storescout lookup com.tencent.xin -c cn

# 3）比較同一支 App 在五個店面的價格
storescout price 479516143 --countries us,cn,jp,gb,de
```

---

## 📖 詳細使用指南

### 全域參數（每個指令通用）
| 參數 | 說明 | 預設值 |
| --- | --- | --- |
| `-c, --country` | 店面代碼（`us`、`cn`、`jp`……） | `us` |
| `-f, --format` | `table` 表格 \| `json` \| `csv` \| `md` \| `html` | `table` |
| `-e, --entity` | `software` \| `iPadSoftware` \| `macSoftware` | `software` |
| `-o, --out` | 輸出至檔案 | 標準輸出 |
| `--no-cache` | 略過本機回應快取 | 關閉 |
| `--timeout` | 單次請求逾時 | `20s` |
| `--data-dir` | 覆寫本機資料目錄 | 系統預設 |
| `--verbose` | 於 stderr 輸出額外診斷資訊 | 關閉 |

> 參數可寫在位置參數**之前或之後**——`storescout search vpngate -c cn -n 3` 與 `storescout search -c cn -n 3 vpngate` 完全等價。

### 🔎 search 搜尋
```bash
storescout search <關鍵字> [參數]
  -n, --limit N     結果數量上限（預設 10）
  -g, --genre X     依主分類篩選：ID（6002）或名稱（"Utilities"）
      --free        只看免費
      --paid        只看付費
      --sort MODE   relevance|rating|popularity|price|price-desc|name|size|updated
  -l, --lang en_us  可選語言提示
```
範例：
```bash
storescout search vpn --free --genre utilities --sort popularity -n 10
storescout search notebook -c jp --sort rating -f md -o notebooks.md
storescout search "修圖軟體" -f json > results.json
```

### 🪪 lookup / get 詳情
```bash
storescout lookup 479516143                       # 詳情卡
storescout lookup com.mojang.minecraftpe          # 用 Bundle ID
storescout lookup 479516143,310633997 -f json     # 批次 + JSON
```

### ⚖️ compare 比較
```bash
# 兩支不同 App 並排比較
storescout compare 479516143 310633997 -c us
# 同一支 App 跨店面比較
storescout compare 479516143 --countries us,jp,gb
```

### 🌍 price 多店面價格
```bash
storescout price 479516143 --countries us,cn,jp,gb,de,tr
storescout price 479516143 310633997 --countries us,jp,de -f json
```
顯示 `n/a` 代表該 App 未在此店面上架。價格一律以各店面**當地貨幣**呈現，StoreScout 不會憑空捏造匯率。

### 🕰️ watch 本機追蹤流程
```bash
storescout watch add 479516143 -c us    # 加入追蹤，並存一條基線快照
storescout watch list                    # 檢視追蹤清單（支援 -f json）
storescout watch sync                    # 重新整理所有追蹤 App（建議排程執行）
storescout watch diff                    # 回報版本／價格／評分變化
storescout watch timeline 479516143      # 查看完整本機歷史
storescout watch rm 479516143            # 取消追蹤
```
把 `watch sync` 掛到排程（cron／工作排程器／launchd），再用 `watch diff` 產出結果：
```cron
# 每天 09:00 更新快照，並把變更追加到紀錄檔
0 9 * * * /usr/local/bin/storescout watch sync && /usr/local/bin/storescout watch diff >> ~/storescout-changes.log
```
> ℹ️ Apple 公開端點只提供**當前**版本，因此歷史版本／價格點來自**你自己長期累積**的快照——StoreScout 如實說明這點，絕不編造歷史資料。

### 🖥️ report 報告
```bash
storescout report -q "生產力工具" -c us -n 25 -o report.html   # 依搜尋產生
storescout report --watch -o watchlist.html                   # 依觀察清單產生
```

### 📚 genres 分類 與 ⚙️ config 設定
```bash
storescout genres                  # 列出分類 ID（亦支援 -f json）
storescout config get              # 檢視生效設定與資料目錄
storescout config set country jp   # 持久化預設店面
storescout config set format json
```

### 🗂️ 資料存在哪裡？
| 系統 | 資料目錄 | 快取目錄 |
| --- | --- | --- |
| Linux | `$XDG_DATA_HOME/storescout` 或 `~/.local/share/storescout` | `~/.cache/storescout` |
| macOS | `~/Library/Application Support/storescout` | `~/Library/Caches/storescout` |
| Windows | `%AppData%\StoreScout` | `%LocalAppData%\StoreScout\cache` |

其中 `watchlist.json` 與 `snapshots/*.jsonl` 都是人可讀的純 JSON，隨時可檢視或備份。

### 📷 輸出範例

一份真實產生的儀表板已隨專案提供：[`docs/sample-report.html`](sample-report.html)，用任意瀏覽器開啟即可。各指令的終端機範例請見上方；也歡迎社群貢獻截圖（請見貢獻指南）。

---

## 💡 設計思路與迭代規劃

### 為什麼這樣設計
- **只用標準函式庫** ⇒ 程式碼可稽核、建置可重現，產出的靜態執行檔極小，並能乾淨地交叉編譯到六大系統／架構組合。
- **只用公開端點** ⇒ 不需憑證、不遊走在登入鑑權與 DRM 的灰色地帶，工具永遠安全、合規。
- **本地優先的歷史** ⇒ 觀察清單與快照永不離開本機，零遙測、零伺服器。
- **清楚的套件結構** ⇒ `appstore`（傳輸層）、`store`（持久化）、`render`（格式化）、`cli`（指令）各自獨立可測；測試套件以 httptest 與測試夾具實作、完全離線，並於 `-race` 下通過。

### 迭代路線 🛣️
- [ ] App 評論／評價擷取與口碑摘要
- [ ] `watch diff --notify` 桌面／Webhook 通知
- [ ] 互動式 TUI 介面
- [ ] 快照匯出 SQLite 與趨勢圖表
- [ ] 開發者／發行者查詢與「此開發者旗下 App」
- [ ] 在公開端點支援範圍內補上 Apple TV、Apple Watch 實體

優先順序由社群投票與 PR 共同決定，歡迎開 Issue 提出想法。

---

## 📦 打包與部署指南

### 跨平台發布建置
```bash
make release                 # 或：VERSION=1.0.0 bash scripts/build.sh
```
建置後會在 `dist/` 產生 `linux/{amd64,arm64}`、`darwin/{amd64,arm64}`、`windows/{amd64,arm64}` 的壓縮檔，以及 `SHA256SUMS.txt`。建置參數為 `CGO_ENABLED=0`、`-s -w` 去除符號、`-trimpath` 確保可重現。

### 校驗下載
```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

### 以服務／排程方式部署
StoreScout 就是一個靜態執行檔，設定存於上述資料目錄——複製到任意位置，再為 `watch sync`＋`watch diff` 設定排程即可，不需資料庫、常駐程序或開啟連接埠。

### 相容環境矩陣
| | linux x86_64/arm64 | macOS Intel/Apple 晶片 | Windows x86_64/arm64 |
| --- | --- | --- | --- |
| 預編譯執行檔 | ✅ | ✅ | ✅ |
| CI 涵蓋 | ✅（ubuntu/macos/windows） | ✅ | ✅ |

---

## 🤝 貢獻指南

非常歡迎貢獻！完整流程請見 [CONTRIBUTING.md](../CONTRIBUTING.md)。簡述如下：

1. 🍴 Fork 並開新分支：`git checkout -b feat/my-feature`
2. 🧪 補上測試，並確認 `make fmt && make vet && make race` 全數通過
3. ✍️ 提交訊息遵循[約定式提交](https://www.conventionalcommits.org/)：`feat:`、`fix:`、`docs:`、`refactor:`、`test:`、`chore:`
4. 🔀 發起 Pull Request，說明問題與解法

回報 Bug 時請附上：執行的指令、店面、預期與實際輸出。交流請保持友善與建設性，具體規範請見 CONTRIBUTING.md。

---

## 🔒 隱私與法律聲明

- StoreScout 只連線 Apple 公開的 `itunes.apple.com` 詮釋資料端點，絕不索取、儲存或傳送 Apple ID 與密碼。
- 無任何統計、遙測或回傳；觀察清單與快照只存於本機。
- StoreScout 為**獨立**專案，與 Apple Inc. 無隸屬、背書或贊助關係。「App Store」「iPhone」「iPad」「macOS」皆為 Apple Inc. 商標。
- 請自行確保你對所取得公開詮釋資料的使用符合 Apple 相關條款。

---

## 📄 開源授權

以 [MIT 授權](../LICENSE) 開源。© 2026 gitstq
