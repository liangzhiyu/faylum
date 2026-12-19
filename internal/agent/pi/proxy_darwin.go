package pi

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

// Finder-launched processes do not inherit shell proxy variables. Apply the
// system proxy only to Codex, and preserve explicit HTTP proxy configuration.
func proxyEnvironment(env []string) ([]string, func(), error) {
	cleanup := func() {}
	values := map[string]string{}
	for _, item := range env {
		if k, v, ok := strings.Cut(item, "="); ok {
			values[k] = v
		}
	}
	if values["FAYLUM_SYSTEM_PROXY"] != "1" || values["HTTPS_PROXY"] != "" || values["https_proxy"] != "" {
		return env, cleanup, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/usr/sbin/scutil", "--proxy").Output()
	if err != nil {
		return env, cleanup, nil
	}
	settings := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(HTTPSEnable|HTTPSProxy|HTTPSPort|HTTPEnable|HTTPProxy|HTTPPort|SOCKSEnable|SOCKSProxy|SOCKSPort)\s*:\s*(\S+)\s*$`).FindAllStringSubmatch(string(data), -1) {
		settings[m[1]] = m[2]
	}
	address := ""
	for _, scheme := range []string{"HTTPS", "HTTP", "SOCKS"} {
		if settings[scheme+"Enable"] != "1" || settings[scheme+"Proxy"] == "" || settings[scheme+"Port"] == "" {
			continue
		}
		host := net.JoinHostPort(settings[scheme+"Proxy"], settings[scheme+"Port"])
		if scheme == "SOCKS" {
			dialer, e := proxy.SOCKS5("tcp", host, nil, &net.Dialer{Timeout: 15 * time.Second})
			if e != nil {
				return env, cleanup, fmt.Errorf("Unable to initialize system SOCKS proxy")
			}
			address, cleanup, err = startProxyBridge(dialer.(proxy.ContextDialer).DialContext)
			if err != nil {
				return env, cleanup, fmt.Errorf("Unable to start system proxy bridge")
			}
		} else {
			address = (&url.URL{Scheme: "http", Host: host}).String()
		}
		break
	}
	if address == "" {
		return env, cleanup, nil
	}
	// Bun understands HTTP CONNECT proxies, but not macOS's SOCKS settings.
	env = append(env, "HTTPS_PROXY="+address, "https_proxy="+address)
	return env, cleanup, nil
}

func startProxyBridge(dial func(context.Context, string, string) (net.Conn, error)) (string, func(), error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", func() {}, err
	}
	var mu sync.Mutex
	connections := map[net.Conn]bool{}
	closed := false
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "CONNECT required", http.StatusMethodNotAllowed)
			return
		}
		if _, _, err := net.SplitHostPort(r.Host); err != nil {
			http.Error(w, "Invalid destination", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		remote, err := dial(ctx, "tcp", r.Host)
		if err != nil {
			http.Error(w, "System proxy connection failed", http.StatusBadGateway)
			return
		}
		defer remote.Close()
		local, buf, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer local.Close()
		mu.Lock()
		if closed {
			mu.Unlock()
			return
		}
		connections[local] = true
		connections[remote] = true
		mu.Unlock()
		defer func() { mu.Lock(); delete(connections, local); delete(connections, remote); mu.Unlock() }()
		if _, err = buf.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		if buf.Flush() != nil {
			return
		}
		done := make(chan struct{})
		go func() { _, _ = io.Copy(remote, buf); _ = remote.Close(); close(done) }()
		_, _ = io.Copy(local, remote)
		_ = local.Close()
		<-done
	})
	go func() { _ = server.Serve(listener) }()
	cleanup := func() {
		_ = server.Close()
		mu.Lock()
		closed = true
		for conn := range connections {
			_ = conn.Close()
		}
		mu.Unlock()
	}
	return "http://" + listener.Addr().String(), cleanup, nil
}
