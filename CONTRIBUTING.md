# 参与开发

Faylum 当前支持 macOS，使用 Go、系统 WKWebView 和固定版本的 pi 独立运行时。构建要求见 README。Windows 客户端尚未实现。

## 本地开发

```sh
./scripts/prepare-pi.sh
make check
make ui-check
make build
```

首次下载需要网络。Go 集成测试使用临时目录和本地模拟服务；缺少 pi 时会跳过相关测试，因此提交前先准备运行时。真实模型测试需显式启用，会消耗用户配额。

手动联调必须隔离应用设置和 pi 数据。下面的目录可重复使用，请勿提交其中的凭据或会话：

```sh
mkdir -p .cache/dev/config .cache/dev/pi
FAYLUM_CONFIG_DIR="$PWD/.cache/dev/config" \
PI_CODING_AGENT_DIR="$PWD/.cache/dev/pi" \
go run ./cmd/faylum
```

第三方扩展可能使用自己的存储目录；以上变量只隔离 Faylum 和 pi 的共享配置。测试扩展前检查其路径规则。

## 修改边界

- 入口放在 `cmd/`，内部实现放在 `internal/`，平台代码使用平台后缀。
- 前端保持原生 JavaScript，脚本顺序由 `index.html` 定义。
- 修改用户配置时保留未知字段，不覆盖其他 pi 客户端的数据。
- 用户可移除预装扩展；升级或重启不得恢复已移除项。
- 不通过工具名称或模型回答中的特定文字修补通用交互。
- 预装第三方源码升级应固定版本、验证来源校验值，并保留许可证。

## 提交前验证

运行 `make check`；涉及并发或进程生命周期时运行 `go test -race ./...`。界面改动运行 `make ui-check`，并构建后在真实应用中验证。WebKit 测试不能替代原生窗口拖动、快捷键、多显示器或授权验收。

变更说明应包含问题、行为变化、验证结果和已知限制。不要提交密钥、会话、个人路径、构建产物或图标探索草稿。开发包使用 ad-hoc 签名，正式发布按 [发布流程](docs/RELEASE.md) 执行。
