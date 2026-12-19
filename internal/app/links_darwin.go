package app

import (
	"fmt"
	"github.com/egoist/mygo"
	"net/url"
)

func openLink(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return fmt.Errorf("仅支持 HTTP 或 HTTPS 链接")
	}
	return mygo.Shell.OpenExternal(u.String())
}
