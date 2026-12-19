# macOS 发布

## 用户数据与凭据

安装包仅包含程序、固定版本 pi 和内置扩展。用户首次启动时自己配置 API 密钥或登录 ChatGPT，不预置开发者账号、模型密钥、Tavily 密钥或本机扩展路径。

- 应用数据：`~/Library/Application Support/Faylum/`，目录权限 `0700`。
- API 密钥：共享 pi 的 `auth.json`；Tavily 密钥：共享目录的 `tavily.json`，权限 `0600`。
- ChatGPT 登录：沿用共享 pi 原生 `auth.json`，权限 `0600`；授权与刷新仍由 pi 管理。启动 pi 前检查普通文件类型并收紧现有权限。
- 新用户生成文件：`~/Documents/Faylum/`。设置中显示实际默认路径。
- 如果旧 `workspace/` 有文件，继续使用该目录，不自动移动或删除用户文件。可在设置中选择新目录。

本版采用当前用户可读的明文凭据文件，没有额外加密层。同一用户权限的进程及获得磁盘读取能力的软件可能读取它们；文件权限不隔离同一用户下的 Agent 工具或本地扩展。只安装可信扩展。不要上传用户数据目录、会话或凭据文件用于诊断。更新程序不覆盖用户数据目录。

开发/测试同时设置 `FAYLUM_CONFIG_DIR` 和 `PI_CODING_AGENT_DIR` 以隔离桌面与 pi 数据，不把开发目录打进安装包。凭据不要放在程序资源目录、工作文件夹、仓库或日志中。

## 开发包

```sh
./scripts/build.sh
```

每次从临时目录组装开发包，通过资源检查和 ad-hoc 签名验证后替换 `dist/Faylum.app`。替换成功后删除旧副本。

扫描检查私有文件名、常见密钥模式和当前本机凭据值；报错只显示文件路径，不显示密钥。扫描是补充检查，无法识别所有未知格式的秘密。不要手动向资源白名单加入用户目录。

## 正式发布

前提：Apple Developer ID Application 证书已安装，并已通过 `xcrun notarytool store-credentials` 把公证凭据存入发布机器的钥匙串。签名私钥、公证凭据不得提交仓库。也需要在实际支持的 macOS/CPU 上测试授权、快捷键、流式生成、工具和升级。

```sh
export FAYLUM_SIGN_IDENTITY='Developer ID Application: YOUR COMPANY (TEAMID)'
export FAYLUM_NOTARY_PROFILE='faylum-release'
export FAYLUM_VERSION='0.1.0'
./scripts/release-macos.sh
```

脚本重新下载 pi 并核验固定 SHA-256，依次执行测试、干净构建、产物扫描、原生库及可执行文件 Developer ID 签名、Hardened Runtime、公证、票据装订和 Gatekeeper 检查。全部通过后才将 ZIP 与 SHA-256 放到 `dist/releases/`。失败时不会产出本次新的正式包。不要通过关闭 Gatekeeper 或取消安全属性来替代这些步骤。

pi 的 Bun 运行时需要 JIT，Faylum 的 purego 回调需要动态执行内存，因此显式签署相关运行时权限；未开启禁用库校验或调试权限。证书环境下的实际运行仍是发布验收项。

当前脚本只构建本机 CPU 架构。分别在 Apple Silicon 和 Intel 环境构建、验收，不将单架构包标成 Universal。

第三方许可证随包放在 `Contents/Resources/licenses/`。升级 Go 依赖或 pi 时同步审查许可证及运行时资源清单。

## Windows 边界

本次不发布 Windows 客户端。`internal/paths` 已预留 Known Folder API：工作目录取系统 Documents 下的 `Faylum`，应用数据取 LocalAppData 下的 `Faylum`，支持目录重定向。`config.Credentials` 是凭据接口；Windows 实现需要用户级 ACL 或系统凭据库，不能用 POSIX `0600` 代替 ACL。

仍需完成 Windows 窗口、快捷键、进程管理、凭据实现、安装器与签名，并在 Windows 真机验收。


应用目录统一使用 Faylum；开发和测试需同时指定 `FAYLUM_CONFIG_DIR` 和 `PI_CODING_AGENT_DIR` 隔离配置。

## 本地测试安装包与图标

`make package` 生成 `dist/packages/Faylum-版本-macos-架构-dev.dmg` 和 SHA-256 校验文件。打开后将应用拖入 Applications。这是 ad-hoc 签名、未经 Apple 公证的测试包，正式发布继续使用 `make release`。

需要节省磁盘空间时，打包后运行 `make clean-intermediates`。它删除展开的开发包和下载的 pi 运行时，保留安装包、校验文件和本地开发配置。下次执行 `make build` 或 `make run` 时会重新下载运行时。

图标源文件为 `assets/app-icon.png`，构建时由 `scripts/prepare-icon.sh` 直接生成构建暂存目录内的 `Faylum.app/Contents/Resources/Faylum.icns`；单独运行脚本默认输出 `dist/Faylum.icns`。生成文件不写回源码目录。

macOS 子进程默认设置 `NODE_USE_SYSTEM_CA=1`，使用系统已信任的证书，适配企业代理。保留用户显式证书环境变量；不关闭 TLS 校验、不安装或打包企业证书。
