# 代码结构与边界

使用 Go 常见的 `cmd` / `internal` 布局。项目目前是 macOS 桌面应用，不建立没有外部调用者的 `pkg` 或多层 service/repository 抽象。

```text
cmd/
  faylum/                 macOS 应用入口，锁定 AppKit 主线程
  mock-provider/         本地模型模拟服务，用于联调
internal/
  app/                   应用编排与 macOS 适配
    run_darwin.go        生命周期、单实例、资源加载
    bindings_darwin.go   MyGo 服务及可供页面调用的方法
    menu_darwin.go       系统菜单
    conversation.go     请求、取消、自动新会话
    settings.go         设置与凭据保存
    auth.go             授权交互编排
    *_darwin.go         窗口、屏幕、快捷键、文件选择、系统语言
  agent/
    client.go            Agent 接口和事件
    pi/                  pi 子进程、RPC、配置转换、代理与授权
  config/                配置、校验、原子保存与凭据接口
  paths/                 应用数据和工作文件夹策略
  pistore/               pi 共享存储、字段合并、凭据和一次性迁移
  extensions/            扩展元信息读取
  hotkey/                快捷键解析
  i18n/                  本地化消息与语言目录
  ui/                    嵌入资源服务、安全 Markdown 渲染
    web/
      bridge.js          MyGo 服务调用和事件订阅
      core.js            共享界面状态、页面切换和错误处理
      locale.js          文案解析与界面语言
      settings.js        设置表单、快捷键录制、自动保存
      extensions.js      内置工具、扩展列表与菜单
      auth.js            Codex 授权界面
      conversation.js    对话、思考/工具记录、提问卡片
      layout.js          窗口尺寸、失焦行为与阅读位置
      app.js             最终初始化入口
      index.html         页面结构与脚本顺序
      style.css          界面样式
extensions/              随包的 pi 扩展
scripts/                 下载、构建、发布和 WebKit 检查
  ui/                    原生 WebKit 测试用例
licenses/                随包第三方许可证
docs/                   当前架构与发布说明
```

前端使用顺序加载的原生 JavaScript 文件，共享同一个 WebView 全局作用域；`index.html` 是加载顺序的唯一来源，初始化入口放在最后。没有 Node、打包器或额外框架。WebKit 测试从同一 HTML 读取脚本顺序，避免测试入口与安装包不一致。Go 仅服务已嵌入的 HTML、CSS、JS 资源。

界面通过 `mygo.call` 调用 `Faylum` 服务。Go 将请求交给 pi RPC，再通过 MyGo 事件把增量、渲染后的 Markdown 和交互提示送回页面。拖动区域由 CSS 的 `--app-region` 指定。语言目录在页面启动时读取一次，设置保存和刷新只传输当前配置。

平台特定代码使用 `_darwin.go` 后缀。Windows 目前只有目录适配，完整应用和子进程实现尚未适配；其凭据实现应满足 `config.Credentials` 接口，客户端尚未完成。不要把 POSIX 文件权限当作 Windows ACL。

## 验证入口

- `make check`：Go 测试、vet、发布扫描器测试。
- `make ui-check`：设置/授权、多语言、阅读位置、工具记录和页面返回。
- `make desktop-check` 在真实 MyGo 窗口中保存测试模型并提问，验证本地 pi 的回答、Markdown 渲染和窗口收起。
- `make build`：干净组装开发包并扫描产物。
- `make release`：正式签名、公证与发行包，配置要求见 [RELEASE.md](RELEASE.md)。

Go 测试与对应代码同目录。真实模型/Tavily 测试需要显式环境变量启用，常规检查不会使用个人账号或真实密钥。历史验收结果不代表当前构建已在其他机器或 Windows 验收。

## pi 共享资源

生产入口使用 `PI_CODING_AGENT_DIR` 或 `~/.pi/agent`。`internal/pistore` 负责备份、迁移、原子字段合并；配置写入兼容 pi 的 `.lock` 目录协议。`extensions/pi-settings` 在独立 RPC helper 中调用固定版本 pi 的 SettingsManager / DefaultPackageManager，不执行用户扩展，不使用系统 Node。运行时会话直接读取共享配置，不生成覆盖 models/settings，也不指定私有 session-dir。

模型请求不通过桌面桥传递密钥。OAuth helper 使用同一 auth.json。扩展在下一次新会话重新加载；正在输出的会话保留当前资源快照。两端同时启动会产生不同 session 文件。

验证：`go test ./...`、`python3 scripts/check-pi-shared.py`、原生 WebKit 设置测试。共享集成测试使用临时目录和本地模拟 API，不依赖真实账户或联网搜索。
