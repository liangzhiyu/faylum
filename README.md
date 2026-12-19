# Faylum

Faylum 是用 Go 和 MyGo 实现的 macOS 菜单栏问答应用。MyGo 管理窗口、全局快捷键、菜单和系统 WKWebView，内置的 pi 0.84.2 负责模型调用、工具循环和会话。pi 使用自带 Bun 运行时的官方独立可执行文件。

按 `⌥Space` 唤起，输入后回车。用户消息靠右，Markdown 回答流式显示，底部可以继续追问。再次按快捷键或 Esc 收起。设置页按 Esc 返回原来的输入或对话页。首次输入条在失焦后收起；设置页与主对话失焦仍显示，方便浏览器授权和对照。拖动内容周围的空白区域可移动窗口。快捷键唤起时跟随鼠标所在屏幕；窗口已在另一屏显示时会移到当前屏，同屏再次按快捷键收起。唤起位置由屏幕定位逻辑管理，并避开菜单栏和 Dock。

## 构建与运行

```sh
./scripts/build.sh
open dist/Faylum.app
```

从源码构建需要 macOS 13+、Go 1.27.3+ 和 Xcode Command Line Tools。直接打开已构建的应用即可运行。首次构建下载固定版本 pi，校验官方发布的 SHA256；后续复用 `.cache/`。无 npm/Node 构建步骤。当前验收平台为 macOS arm64。产物采用本机 ad-hoc 签名，未做 Apple 公证。

## 设置

菜单栏 `✦ → 设置…` 或 `⌘,` 打开设置。顶部「通用 / 模型 / Agent / 扩展」切换分类。通用页管理快捷键、会话保留时间和界面语言；模型页管理来源、登录与 API 配置；Agent 页管理系统提示词、工作文件夹和内置工具；扩展页的「⋯ → 详情」用于查看信息与配置，更多菜单也提供移除操作。输入停止后自动保存，选择项修改后立即保存；密钥结束编辑后保存并显示遮罩。底部显示保存状态，失败时保留输入。

- API 支持 `openai-completions`、`openai-responses`、`anthropic-messages`。协议由配置文件指定，默认 OpenAI 兼容。远程地址须为 HTTPS，本机允许 HTTP。
- API 密钥留空保留已有值；保存后显示遮罩，不回读密钥。不访问 macOS 钥匙串。
- 会话保留时间支持立即、收起 1 / 10 / 30 分钟后，或始终保留；默认 10 分钟。窗口打开期间不计时清空。
- “按需联网搜索 · Tavily”让模型判断是否调用 `web_search`。搜索配置支持密钥、每轮次数（0 不限）、结果数（1–20）、标准/深入。默认 3 次、5 条、标准；整轮仍受 3 分钟超时和手动停止约束。
- “Agent”页支持工作文件夹（可通过系统文件夹选择器选取）、工具多选卡片；扩展文件夹在“扩展”页点击选择。内置工具沿用 pi 的共享 `defaultTools` 设置。首次使用且没有已保存的工具选择时，默认勾选七项内置工具：`read`、`grep`、`find`、`ls`、`write`、`edit` 和 `bash`。可以按需取消，包括全部取消，重启后沿用已保存的选择。内置工具区仅显示七个 pi 内置工具；扩展工具随扩展开关自动启停，无需另填工具名；内置工具通过 pi 的 `defaultTools` 独立控制。扩展文件夹可添加、更换和移除，已有扩展文件路径继续保留。

工具和扩展以当前用户权限运行；工作目录用于路径解析，不提供文件系统沙箱。只加载显式配置的扩展，不自动加载用户 pi 或项目中的扩展、skills、prompt templates。RPC 的自定义工具可用；扩展的 TUI 组件未接入，标准 RPC 确认、选择、输入和编辑请求在对话面板中展示；取消或请求结束后停止等待。

## 快捷键

| 操作 | 快捷键 |
| --- | --- |
| 唤起 / 收起 | 默认 Option+Space，可修改 |
| 发送 / 换行 | Enter / Shift+Enter |
| 收起 | Esc |
| 设置 | Cmd+, |
| 停止 | Cmd+. |
| 复制本轮 Markdown | Cmd+Shift+C |
| 新对话 | Cmd+N |
| 退出 | Cmd+Q |

## 代码结构

采用 Go 常见的 `cmd / internal` 布局。应用入口、桌面适配、Agent、配置、资源服务分开；前端按设置、授权、扩展、对话和布局拆分，保留原生 JavaScript。

详细目录和边界见 [ARCHITECTURE.md](docs/ARCHITECTURE.md)。

```sh
make check       # Go 测试、静态检查、发布扫描器测试
make ui-check    # 原生 WebKit 交互检查
make desktop-check  # 真实 MyGo 窗口、临时设置与本地模拟模型问答
make build       # 开发包
```

输入 → Go → pi RPC → 模型与工具 → 流式事件 → Go → WKWebView。Go 不再实现模型协议解析、工具循环或维护另一份对话历史。等待 pi 的 `agent_settled` 确认整轮结束。取消/失败后从本轮用户消息处分叉，避免失败轮次进入后续上下文；外部工具已经产生的副作用不会撤销。

pi 异常退出后，下次提问重新启动并开始新会话。修改模型、密钥或 Agent 配置会重建子进程。关闭 App 会取消请求并结束子进程组。

## 配置与数据

Faylum 与终端 pi 共享标准用户目录（默认 `~/.pi/agent`，可用 `PI_CODING_AGENT_DIR` 指定）：

```text
~/.pi/agent/
  models.json               自定义模型与服务
  auth.json                 API 密钥、OAuth 凭据
  settings.json             模型选择、工具和扩展配置
  tavily.json               Tavily 密钥与搜索参数
  faylum/tavily/index.ts     首次迁移安装的 Tavily 扩展
  sessions/<工作目录编码>/    pi 标准会话文件
~/Library/Application Support/Faylum/
  config.json               快捷键、界面语言、会话超时
  backups/pi-shared-*/       迁移前私有备份
  pi-shared-v1               一次性迁移记录
```

设置页读取共享配置，保存时合并修改的字段。登录、退出登录、修改模型密钥会影响同一用户的终端 pi。凭据在本机明文文件中保存，目录权限 0700、文件权限 0600；打包不包含这些文件。扩展配置、会话和密钥不会复制进 App。

初次迁移先备份两边数据，保留现有 pi 的同名配置。需要替换密钥时先确认，迁移选择写入私有 `pi-migration-choices.json`（例如 `{"antchat":"faylum"}`）。备份含敏感数据，请按凭据文件保护。原工作文件夹和扩展源文件保留。

模型声明由 pi 解析；设置页保留自定义 API 和 ChatGPT（Codex）两个来源，共享模型自动归入对应来源；自定义来源可编辑已配置服务的地址、密钥和模型 ID。其他 pi 模型字段原样保留。Tavily 参数保存在 `tavily.json` 的 `apiKey`、`maxCalls`、`maxResults`、`depth` 字段，终端 pi 同样读取。系统提示词和工作目录使用共享设置中的 `faylumSystemPrompt`、`faylumWorkingDirectory` 字段，供桌面入口使用。

会话按 pi 标准格式和工作目录分组保存。每个入口创建自己的会话文件，避免并发写同一会话。保留自动新会话超时；当前没有历史浏览界面，终端可通过 pi 的会话恢复功能打开这些记录。

## 扩展

扩展统一显示在一个列表中。安装包携带 Tavily、`@juicesharp/rpiv-ask-user-question@2.12.0` 和 `pi-memory@0.4.2`，以及提问扩展的 `@juicesharp/rpiv-config@2.12.0` 依赖。代码复制到 pi 用户目录的 `faylum/` 下并注册为本地扩展；无需用户运行 npm install。首次采用此预装方案时，匹配的 npm 注册转换为本地路径，保留启停状态，旧源码与配置文件不删除。`settings.json.faylumPreinstalled` 记录初始化状态，用户移除后不会因重启或升级被重新注册。当前不自动覆盖用户目录里的预装源码。pi-memory 的基础记忆读写无需 qmd，语义搜索仍需另行安装 qmd。发布资源的固定版本、npm 来源与 SHA-512 校验记录见 `extensions/preinstalled/sources.json`；MIT 许可随包保留，不包含个人配置、密钥或记忆数据。

在设置 → 扩展中点击「添加扩展 → 从链接安装」，输入 `npm:包名`（可带版本）或 `git:github.com/用户/仓库`，使用 pi 原生包管理器安装。包列表来自 pi 的用户级 `settings.json.packages`，与同一配置目录的终端 pi 共享。菜单支持更新、扩展启停和移除；依赖、版本锁定和资源发现遵循 pi 的原生规则，固定 npm 版本不会被「更新」提升到最新版。包内的技能、提示词等资源同样由 pi 加载；启停菜单仅控制该包的扩展，移除则注销整个包。安装过程可取消，取消后重新读取配置，已完成的下载步骤可能保留。

在「添加扩展」菜单中点击「从本地文件夹添加」可直接选择本地目录。移除本地扩展或本地包仅取消注册，保留源文件；原生移除远程包会同时处理 pi 管理的安装文件。参考 `extensions/tavily/index.ts`。

Faylum 的 Go 界面和内置 pi 运行时不需要系统 Node。**安装 npm 包需要 pi 配置的包管理器，默认为 npm（依赖 Node）；Git 包需要 Git，有依赖的 Git 包也可能调用包管理器。** pi 的 `npmCommand` 设置可指定其他受支持的命令（如 `["bun"]`，需要已安装 Bun），Faylum 不覆盖此设置，也不会自动安装系统运行时。包管理操作会执行第三方安装脚本，仅安装可信来源；运行中的对话或授权结束后才能操作。

Tavily 直接请求官方 `https://api.tavily.com/search`，密钥不会进入模型工具结果。发送给搜索服务的是模型生成的查询；关闭搜索后不加载 Tavily 扩展。工具失败会传回模型，由模型给出回答。

## 验证

```sh
./scripts/prepare-pi.sh
go test -race ./...
go vet ./...
swift scripts/check-ui.swift
./scripts/build.sh
codesign --verify --deep --strict --verbose=2 dist/Faylum.app
```

集成测试使用真实 pi 独立程序和本地模拟 API，覆盖连续上下文、新会话、三种协议、取消回滚、进程崩溃恢复、内置工具、自定义扩展、Tavily 参数与次数上限。未下载 pi 时相关集成测试会标记跳过。

真实模型和 Tavily 验证（读取已配置的本机凭据，会使用 API 配额）：

```sh
FAYLUM_TEST_PI_LIVE=1 go test ./internal/app -run TestPiLive -v -count=1
```

本地模拟模型：`go run ./cmd/mock-provider`，地址 `http://127.0.0.1:18765/v1`，模型任意，关闭联网搜索即可验收 UI。测试会对本地地址绕过终端代理。

## 多语言

「通用」中可选择界面语言，修改自动保存。界面默认跟随 macOS 首选语言。支持英语、简体中文、繁体中文、西班牙语、法语、德语、葡萄牙语（巴西）、俄语、日语、韩语、印地语、印度尼西亚语、阿拉伯语和希伯来语。

界面切换立即应用到设置、菜单栏、状态和操作标签；阿拉伯语与希伯来语使用 RTL，地址、路径和代码保持 LTR。系统文件选择器的系统按钮仍跟随 macOS 语言。模型请求直接使用用户输入，不额外附加语言指令。可在提问或系统提示词中指定回复语言。

共享文案位于 `internal/i18n/locales/*.json`，使用稳定消息键和英文回退。配置字段为 `language`（`auto` 或支持的语言代码）。错误使用消息键与参数传给界面；技术诊断以英文回退，服务端原始错误保留原文。第三方扩展自带文本保持原文；模型生成的问题、选项按模型与用户提示词生成。

验证：`go test -race ./...`、`go vet ./...`、`swift scripts/check-ui.swift`。

### ChatGPT / Codex authorization

In Settings → Models, choose **ChatGPT (Codex)** as the model source, sign in,
and select a model from pi's catalog. The login method selector, browser callback,
device-code fallback, credential persistence and refresh use the bundled pi
`ModelRuntime` and its built-in `openai-codex` provider. No Node installation is
required. Custom API settings are retained when switching sources.

Faylum uses the shared pi `~/.pi/agent/auth.json` (or `PI_CODING_AGENT_DIR`).
Tokens never enter the webview. Sign out also removes the credential used by terminal pi.
The internal `extensions/codex-auth` adapter runs in a dedicated RPC helper, with
no user extensions or tools loaded. It forwards pi's authorization UI events and
model names only. Account login must be completed by the user in the browser;
account access and model availability remain subject to the provider.

Codex authorization and model requests follow the macOS HTTPS/HTTP or SOCKS proxy
when no explicit HTTPS proxy environment variable is provided. SOCKS is adapted
through a temporary local CONNECT tunnel; TLS verification stays enabled. Browser
callback success alone does not confirm token exchange or saved credentials.


## 发布

正式发布流程见 [docs/RELEASE.md](docs/RELEASE.md)。`scripts/build.sh` 生成本机开发包；公开分发使用 `scripts/release-macos.sh`，必须通过 Developer ID 签名、公证和产物检查。

新用户默认工作目录为 `~/Documents/Faylum/`，设置中显示实际默认路径。旧版 `workspace/` 中已有文件时继续使用旧位置，不自动移动或删除文件。


应用目录统一使用 Faylum；开发和测试需同时指定 `FAYLUM_CONFIG_DIR` 与 `PI_CODING_AGENT_DIR` 隔离数据。

扩展的「⋯ → 详情」统一进入详情页，展示名称、描述、版本/作者与完整路径。Tavily 在相同布局下展示专用参数；本地扩展提供更改路径入口，已安装的扩展包展示只读路径。通用页面不猜测第三方扩展的配置文件格式，也不创建新的配置协议。

## 参与开发

开发约定、隔离数据和验收要求见 [CONTRIBUTING.md](CONTRIBUTING.md)。
本仓库尚未声明项目自身的开源许可证；`licenses/` 与预装扩展中的许可证仅覆盖对应第三方组件。公开发布源码前需由维护者确定项目许可证。
