<div align="center">

# 🍊 StoreScout 应用商店侦察兵

**App Store 情报、降价与版本追踪工具 —— 跨平台、零依赖、无需 Apple ID。**

🌐 **语言切换：** [English](../README.md) · 简体中文 · [繁體中文](README.zh-TW.md)

[![CI](https://github.com/gitstq/storescout/actions/workflows/ci.yml/badge.svg)](https://github.com/gitstq/storescout/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](../LICENSE)
[![Go](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go&logoColor=white)](../go.mod)
[![Release](https://img.shields.io/github/v/release/gitstq/storescout?color=orange&label=Release)](https://github.com/gitstq/storescout/releases/latest)

</div>

---

## 📥 下载（v1.0.0）

每个 [Release](https://github.com/gitstq/storescout/releases/latest) 都附带开箱即用、无任何运行时依赖的可执行文件：

| 平台 | 架构 | 下载 |
| --- | --- | --- |
| 🐧 Linux | x86_64（amd64） | [`storescout_1.0.0_linux_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz) |
| 🐧 Linux | ARM64 | [`storescout_1.0.0_linux_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_arm64.tar.gz) |
| 🍎 macOS | Intel（amd64） | [`storescout_1.0.0_darwin_amd64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_amd64.tar.gz) |
| 🍎 macOS | Apple 芯片（arm64） | [`storescout_1.0.0_darwin_arm64.tar.gz`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_darwin_arm64.tar.gz) |
| 🪟 Windows | x86_64（amd64） | [`storescout_1.0.0_windows_amd64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_amd64.zip) |
| 🪟 Windows | ARM64 | [`storescout_1.0.0_windows_arm64.zip`](https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_windows_arm64.zip) |

> 每个压缩包均提供 `SHA256SUMS.txt` 校验清单用于核验完整性。macOS 提示：本程序未做苹果签名，如被 Gatekeeper 拦截，可执行 `xattr -d com.apple.quarantine storescout` 解除隔离。

---

## 🎉 项目介绍

**StoreScout（应用商店侦察兵）** 把苹果**公开的** iTunes 搜索/查询元数据，变成一个快速、本地优先的命令行工作台，服务于所有需要研究 iOS / iPadOS / macOS 应用的人：追踪竞品的开发者、对比各地区上架版本的测试同学、寻找跨区差价的价格党，以及希望用私密、可脚本化方式替代手动翻 App Store 的进阶用户。

### 它解决了什么痛点 🧩
- 现有的 App Store 命令行工具大多聚焦于**需要登录的 IPA 下载**，要你交出 Apple ID、双重认证和钥匙串权限；可如果你只是想**查信息**，这既多余又有隐私顾虑。
- App Store 本身的**跨区对比**非常痛苦：170 多个店铺的价格、版本、评分各不相同，想看全就得反复切换账号地区。
- 想**长期盯一个 App**、在它更新或降价的第一时间得到提醒，一直缺少一个轻量、可离线的办法。

### StoreScout 的差异化亮点 ✅
- 🔓 **无需 Apple ID、无需登录、不碰 DRM**——只读苹果公开的元数据接口。
- 🪶 **零第三方依赖**——纯 Go 标准库实现，单个静态二进制约 3 MB。
- 🌍 **覆盖 170+ 店铺**——一条命令即可搜索、查询并对比本地化的价格、版本与评分。
- 🕰️ **本地优先的追踪**——以只追加的 JSONL 快照，在你自己电脑上沉淀真实的版本/价格时间线，绝不上传。
- 🧮 **五种输出格式**——对齐表格、JSON、CSV、Markdown、自包含 HTML 报告。
- 🧰 **为自动化而生**——稳定的退出码、可挂 cron 的 `watch sync`、天然适配管道的 stdout。

> 💡 **灵感来源与原创性：** 项目灵感来自热门 Go 工具 [`ipatool`](https://github.com/majd/ipatool)，它证明了“围绕 App Store 做命令行工具”的真实需求。StoreScout 刻意解决**另一个问题**（情报与追踪，而非登录后下载二进制），从设计到实现全部独立自研，未包含任何第三方代码。

---

## ✨ 核心特性

- 🔎 **强大搜索**：关键词检索，支持客户端分类、免费/付费过滤，以及 8 种排序（`relevance` 相关度、`rating` 评分、`popularity` 热度、`price` 价格升/降、`name` 名称、`size` 体积、`updated` 更新时间）。
- 🪪 **丰富详情**：支持数字 Track ID **或** Bundle ID 查询，可单个可批量；详情卡包含版本、体积、年龄分级、最低系统、语言列表、更新日志与简介。
- 🌐 **多店铺价格矩阵**：一次性对比同一 App 在 `us,cn,jp,gb,de,...` 等店铺的价格，跨区差价一目了然。
- ⚖️ **并排对比**：多个 App 横向对比，或单个 App 跨店铺对比。
- ⭐ **支持 iPhone / iPad / Mac** 三类实体（`software`、`iPadSoftware`、`macSoftware`）。
- 📚 **内置经线上校准的分类表**：`storescout genres` 内置 41 个 App Store 分类 ID，并在客户端正确过滤（公开搜索接口在带关键词时会**静默忽略**服务端分类参数，StoreScout 已替你处理这一坑）。
- 📡 **稳健的网络层**：对 429/5xx 指数退避重试、礼貌限速、TTL 响应缓存，对苹果接口足够友好。
- 💾 **观察清单与快照**：`watch add/sync/diff/timeline` 可检测**版本升级、降价/涨价、评分增长**。
- 🖥️ **HTML 报告**：基于一次搜索或你的观察清单，生成独立的暗色仪表盘网页。
- 🧭 **贴心配置**：可持久化默认项（`config set country jp`），并支持 `STORESCOUT_HOME`、`STORESCOUT_API_BASE` 环境变量覆盖。
- 🈶 **中日韩宽度对齐**：即便应用名包含中/日/韩文字，表格依然整齐对齐。

---

## 🚀 快速开始

### 环境要求
- Linux、macOS、Windows 任一系统即可；无需运行时、无需安装器、无需任何网络账号。
- 若从源码构建，需要 **Go 1.22+**。

### 方式一：下载预编译二进制（推荐）
```bash
# 以 Linux x86_64 为例
curl -L -o storescout.tar.gz https://github.com/gitstq/storescout/releases/latest/download/storescout_1.0.0_linux_amd64.tar.gz
tar -xzf storescout.tar.gz
./storescout_1.0.0_linux_amd64/storescout version
```

### 方式二：用 Go 安装
```bash
go install github.com/gitstq/storescout@latest
storescout version
```

### 方式三：从源码构建
```bash
git clone https://github.com/gitstq/storescout.git
cd storescout
make build          # 或：go build -o storescout .
./storescout help
```

### 30 秒上手
```bash
# 1）搜索美区，按评分取前 5，表格输出
storescout search "procreate" -c us -n 5 --sort rating

# 2）查看 App 详情卡（Track ID 和 Bundle ID 都可以）
storescout lookup 479516143 -c us
storescout lookup com.tencent.xin -c cn

# 3）对比同一 App 在五个店铺的价格
storescout price 479516143 --countries us,cn,jp,gb,de
```

---

## 📖 详细使用指南

### 全局参数（所有命令通用）
| 参数 | 说明 | 默认值 |
| --- | --- | --- |
| `-c, --country` | 店铺代码（`us`、`cn`、`jp`……） | `us` |
| `-f, --format` | `table` 表格 \| `json` \| `csv` \| `md` \| `html` | `table` |
| `-e, --entity` | `software` \| `iPadSoftware` \| `macSoftware` | `software` |
| `-o, --out` | 输出到文件 | 标准输出 |
| `--no-cache` | 跳过本地响应缓存 | 关闭 |
| `--timeout` | 单次请求超时 | `20s` |
| `--data-dir` | 覆盖本地数据目录 | 系统默认 |
| `--verbose` | 在 stderr 输出额外诊断信息 | 关闭 |

> 参数可以写在位置参数**之前或之后**——`storescout search vpngate -c cn -n 3` 与 `storescout search -c cn -n 3 vpngate` 完全等价。

### 🔎 search 搜索
```bash
storescout search <关键词> [参数]
  -n, --limit N     结果数量上限（默认 10）
  -g, --genre X     按主分类过滤：ID（6002）或名称（"Utilities"）
      --free        只看免费
      --paid        只看付费
      --sort MODE   relevance|rating|popularity|price|price-desc|name|size|updated
  -l, --lang en_us  可选语言提示
```
示例：
```bash
storescout search vpn --free --genre utilities --sort popularity -n 10
storescout search notebook -c jp --sort rating -f md -o notebooks.md
storescout search "修图软件" -f json > results.json
```

### 🪪 lookup / get 详情
```bash
storescout lookup 479516143                       # 详情卡
storescout lookup com.mojang.minecraftpe          # 用 Bundle ID
storescout lookup 479516143,310633997 -f json     # 批量 + JSON
```

### ⚖️ compare 对比
```bash
# 两个不同 App 并排对比
storescout compare 479516143 310633997 -c us
# 同一个 App 跨店铺对比
storescout compare 479516143 --countries us,jp,gb
```

### 🌍 price 多店铺价格
```bash
storescout price 479516143 --countries us,cn,jp,gb,de,tr
storescout price 479516143 310633997 --countries us,jp,de -f json
```
显示 `n/a` 表示该 App 在对应店铺未上架。价格一律使用各店铺**本币**显示，StoreScout 不会臆造汇率。

### 🕰️ watch 本地追踪流水线
```bash
storescout watch add 479516143 -c us    # 加入追踪，并保存一条基线快照
storescout watch list                    # 查看追踪清单（支持 -f json）
storescout watch sync                    # 刷新所有追踪 App（建议定时执行）
storescout watch diff                    # 报告版本/价格/评分变化
storescout watch timeline 479516143      # 查看完整本地历史
storescout watch rm 479516143            # 取消追踪
```
把 `watch sync` 挂到定时任务（cron / 任务计划程序 / launchd），再用 `watch diff` 出结果：
```cron
# 每天 09:00 刷新快照，并把变化追加到日志
0 9 * * * /usr/local/bin/storescout watch sync && /usr/local/bin/storescout watch diff >> ~/storescout-changes.log
```
> ℹ️ 苹果公开接口只提供**当前**版本，因此历史版本/价格点来自**你自己长期积累**的快照——StoreScout 对此如实说明，绝不编造历史数据。

### 🖥️ report 报告
```bash
storescout report -q "效率工具" -c us -n 25 -o report.html   # 基于搜索
storescout report --watch -o watchlist.html                 # 基于观察清单
```

### 📚 genres 分类 与 ⚙️ config 配置
```bash
storescout genres                  # 列出分类 ID（也支持 -f json）
storescout config get              # 查看生效配置与数据目录
storescout config set country jp   # 持久化默认店铺
storescout config set format json
```

### 🗂️ 数据存在哪里？
| 系统 | 数据目录 | 缓存目录 |
| --- | --- | --- |
| Linux | `$XDG_DATA_HOME/storescout` 或 `~/.local/share/storescout` | `~/.cache/storescout` |
| macOS | `~/Library/Application Support/storescout` | `~/Library/Caches/storescout` |
| Windows | `%AppData%\StoreScout` | `%LocalAppData%\StoreScout\cache` |

其中 `watchlist.json` 与 `snapshots/*.jsonl` 都是人可读的纯 JSON，可随时查看或备份。

### 📷 输出示例

一份真实生成的仪表盘已随仓库提供：[`docs/sample-report.html`](sample-report.html)，用任意浏览器打开即可。各命令的终端示例见上文；也欢迎社区贡献截图（见贡献指南）。

---

## 💡 设计思路与迭代规划

### 为什么这样设计
- **只用标准库** ⇒ 代码可审计、构建可复现，产出的静态二进制极小，并能干净地交叉编译到六大系统/架构组合。
- **只用公开接口** ⇒ 无需凭证、不游走于登录鉴权与 DRM 的灰色地带，工具始终安全、合规。
- **本地优先的历史** ⇒ 观察清单与快照永不离开本机，零遥测、零服务器。
- **清晰的包结构** ⇒ `appstore`（传输层）、`store`（持久化）、`render`（格式化）、`cli`（命令）彼此独立可测；测试套件基于 httptest 与夹具、完全离线，并在 `-race` 下通过。

### 迭代路线 🛣️
- [ ] App 评论/评价抓取与口碑小结
- [ ] `watch diff --notify` 桌面/Webhook 通知
- [ ] 交互式 TUI 界面
- [ ] 快照导出 SQLite 与趋势图表
- [ ] 开发者/发行商查询与“该开发者旗下应用”
- [ ] 在公开接口支持范围内补充 Apple TV、Apple Watch 实体

优先级由社区投票与 PR 共同决定，欢迎提 Issue 提出想法。

---

## 📦 打包与部署指南

### 全平台发布构建
```bash
make release                 # 或：VERSION=1.0.0 bash scripts/build.sh
```
构建后会在 `dist/` 下生成 `linux/{amd64,arm64}`、`darwin/{amd64,arm64}`、`windows/{amd64,arm64}` 的压缩包，以及 `SHA256SUMS.txt`。构建参数为 `CGO_ENABLED=0`、`-s -w` 去符号、`-trimpath` 保证可复现。

### 校验下载
```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

### 以服务/定时任务方式部署
StoreScout 就是一个静态二进制，配置放在上述数据目录——拷贝到任意位置，再为 `watch sync` + `watch diff` 配好定时任务即可，无需数据库、守护进程或开放端口。

### 兼容环境矩阵
| | linux x86_64/arm64 | macOS Intel/Apple 芯片 | Windows x86_64/arm64 |
| --- | --- | --- | --- |
| 预编译二进制 | ✅ | ✅ | ✅ |
| CI 覆盖 | ✅（ubuntu/macos/windows） | ✅ | ✅ |

---

## 🤝 贡献指南

非常欢迎贡献！完整流程见 [CONTRIBUTING.md](../CONTRIBUTING.md)。简述如下：

1. 🍴 Fork 并新建分支：`git checkout -b feat/my-feature`
2. 🧪 补充测试，并确保 `make fmt && make vet && make race` 全部通过
3. ✍️ 提交信息遵循[约定式提交](https://www.conventionalcommits.org/zh-hans/)：`feat:`、`fix:`、`docs:`、`refactor:`、`test:`、`chore:`
4. 🔀 发起 Pull Request，说明问题与解决方案

提 Bug 时请附上：执行的命令、店铺、预期与实际输出。交流请保持友善与建设性，具体行为准则见 CONTRIBUTING.md。

---

## 🔒 隐私与法律声明

- StoreScout 仅访问苹果公开的 `itunes.apple.com` 元数据接口，绝不索取、存储或传输 Apple ID 与密码。
- 无任何统计、遥测或回传；观察清单与快照只存在本地。
- StoreScout 是**独立**项目，与 Apple Inc. 无隶属、背书或赞助关系。“App Store”“iPhone”“iPad”“macOS”均为 Apple Inc. 商标。
- 请自行确保你对所获取公开元数据的使用符合苹果相关条款。

---

## 📄 开源协议

基于 [MIT 协议](../LICENSE) 开源。© 2026 gitstq
