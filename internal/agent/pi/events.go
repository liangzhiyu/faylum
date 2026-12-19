package pi

func toolStatus(name string) string {
	switch name {
	case "web_search":
		return "正在搜索…"
	case "read":
		return "正在读取文件…"
	case "grep", "find", "ls":
		return "正在查找文件…"
	case "bash":
		return "正在执行命令…"
	case "write", "edit":
		return "正在更新文件…"
	default:
		return "正在调用工具：" + name + "…"
	}
}
