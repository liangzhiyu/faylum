package config

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

func endpoint(base string) (string, error) { return apiEndpoint(base, "openai-completions") }
func apiEndpoint(base, api string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Host == "" {
		return "", errors.New("请输入有效的 Base URL")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("Base URL 不能包含凭据、查询参数或片段")
	}
	ip := net.ParseIP(u.Hostname())
	local := u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return "", errors.New("远端服务必须使用 HTTPS；本机服务可使用 HTTP")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = ""
	suffix := "/chat/completions"
	switch api {
	case "openai-responses":
		suffix = "/responses"
	case "anthropic-messages":
		suffix = "/messages"
	}
	for _, known := range []string{"/chat/completions", "/responses", "/messages"} {
		if strings.HasSuffix(u.Path, known) {
			u.Path = strings.TrimSuffix(u.Path, known)
			break
		}
	}
	u.Path += suffix
	return u.String(), nil
}
