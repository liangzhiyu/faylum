package i18n

import (
	"sort"
	"strings"
)

var diagnostics = map[string]string{
	"请输入有效的 Base URL":              "Enter a valid base URL",
	"Base URL 不能包含凭据、查询参数或片段":      "The base URL must not contain credentials, query parameters or fragments",
	"远端服务必须使用 HTTPS；本机服务可使用 HTTP":  "Remote services require HTTPS; local services may use HTTP",
	"搜索次数应为 0–100，0 表示不限次数":        "Search limit must be 0–100; 0 means unlimited",
	"每次搜索结果数应为 1–20":               "Results per search must be 1–20",
	"搜索深度应为 basic 或 advanced":      "Search depth must be basic or advanced",
	"工具名称无效":                       "Invalid tool name",
	"扩展路径必须为绝对路径":                  "Extension paths must be absolute",
	"扩展路径不存在：":                     "Extension path does not exist: ",
	"工作目录必须为已存在的绝对路径":              "The working folder must be an existing absolute path",
	"会话保留时间仅支持不保留、1、10、30 分钟或始终保留": "Session timeout must be immediate, 1, 10, 30 minutes, or always keep",
	"至少保留一个模型配置":                   "At least one model configuration is required",
	"模型配置 ID 无效":                   "Invalid model configuration ID",
	"请输入配置名称":                      "Enter a configuration name",
	"不支持的 API 协议：":                 "Unsupported API protocol: ",
	"apiKey 仅支持 $NAME 环境变量引用；请通过设置页将实际密钥保存到本机": "apiKey only supports $NAME environment references; store the actual key in Settings",
	"模型 ID 不能为空或重复":                            "Model IDs must be nonempty and unique",
	"不支持的模型 API：":                              "Unsupported model API: ",
	"maxTokens 不能为负数":                          "maxTokens must not be negative",
	"所选模型不在服务的 models 列表中":                     "The selected model is not in the provider's model list",
	"自定义 Header 无效；不执行 shell 命令":               "Invalid custom header; shell commands are not supported",
	"认证和传输 Header 请使用专用配置":                     "Use dedicated settings for authentication and transport headers",
	"请选择模型配置":                                  "Select a model configuration",
	"无效的密钥操作":                                  "Invalid credential operation",
	"请输入 API Key":                              "Enter an API key",
	"配置保存失败且密钥恢复失败：":                           "Settings save and credential recovery failed: ",
	"保存配置失败：":                                  "Could not save settings: ",
	"请先输入内容":                                   "Enter a question first",
	"输入过长，请缩短到 100000 字节以内":                    "Input is too long; use fewer than 100000 bytes",
	"无效请求 ID":                                  "Invalid request ID",
	"请等待当前请求结束":                                "Wait for the current request to finish",
	"请先在设置中填写模型 ID":                            "Enter a model ID in Settings first",
	"本地未找到 API Key，请重新保存":                      "Local API key not found; save it again",
	"未配置 Tavily 密钥，请关闭联网搜索或配置搜索密钥":             "Set a Tavily API key or disable web search",
	"问题已结束":                                    "This question has ended",
	"答案已提交":                                    "The answer has already been submitted",
	"pi 进程已退出，请重新提问":                           "The pi process exited; ask again",
	"pi 进程已退出":                                 "The pi process exited",
	"Agent 已关闭":                                "The agent is closed",
	"无法启动内置 pi，请重新构建或安装 Faylum":                "Could not start pi; rebuild or reinstall Faylum",
	"扩展阻止了新建会话":                                "An extension blocked the new session",
	"pi 扩展加载失败，请检查扩展配置":                        "Could not load a pi extension; check its configuration",
	"模型生成中断":                                   "Model generation interrupted",
	"pi 扩展执行失败：":                               "Extension execution failed: ",
	"扩展阻止回滚":                                   "An extension blocked rollback",
	"密钥文件必须是权限为 0600 的普通文件":                    "The credential file must be a regular file with 0600 permissions",
	"无法读取本地密钥文件":                               "Could not read the local credential file",
	"本地密钥文件格式错误":                               "Invalid local credential file format",
	"仅支持 HTTP 或 HTTPS 链接":                      "Only HTTP and HTTPS links are supported",
	"工具工作目录不存在：":                               "Working folder does not exist: ",
	"快捷键需包含 cmd、ctrl 或 alt，例如 cmd+shift+space": "The shortcut must include cmd, ctrl or alt, for example cmd+shift+space",
	"未知修饰键：":                                   "Unknown modifier: ",
	"使用 cmd/ctrl/alt 搭配字母、数字或 space":           "Use cmd/ctrl/alt with a letter, digit or space",
	"环境变量格式应为 $NAME 或 ${NAME}":                 "Environment references must use $NAME or ${NAME}",
	"注册快捷键事件失败：":                               "Could not register shortcut event: ",
	"快捷键被占用或无法注册（":                             "Shortcut is in use or unavailable (",
	"），请换一个组合":                                 "); choose another combination",
	"环境变量 ":                                    "Environment variable ",
	" 未设置；Finder 启动不会继承终端环境":                   " is not set; apps launched from Finder do not inherit terminal variables",
	"无效的语言设置":                                  "Invalid language setting",
}

func EnglishDetail(text string) string {
	keys := make([]string, 0, len(diagnostics))
	for key := range diagnostics {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, key := range keys {
		text = strings.ReplaceAll(text, key, diagnostics[key])
	}
	return text
}
