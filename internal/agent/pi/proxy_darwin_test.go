package pi

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProxyBridgeTunnelAndCleanup(t *testing.T) {
	echo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		conn, err := echo.Accept()
		if err == nil {
			defer conn.Close()
			_, _ = io.Copy(conn, conn)
		}
	}()
	proxyURL, cleanup, err := startProxyBridge((&net.Dialer{Timeout: time.Second}).DialContext)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	u, _ := url.Parse(proxyURL)
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", echo.Addr(), echo.Addr())
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, &http.Request{Method: "CONNECT"})
	if err != nil || response.StatusCode != 200 {
		t.Fatalf("CONNECT failed: %v", err)
	}
	fmt.Fprint(conn, "tunnel")
	buf := make([]byte, 6)
	if _, err = io.ReadFull(reader, buf); err != nil || string(buf) != "tunnel" {
		t.Fatalf("tunnel failed: %v", err)
	}
	cleanup()
	if _, err = reader.ReadByte(); err == nil {
		t.Fatal("cleanup left tunnel open")
	}
}
func TestProxyEnvironmentRespectsExplicitProxy(t *testing.T) {
	env := []string{"FAYLUM_SYSTEM_PROXY=1", "https_proxy=http://explicit.invalid:1234"}
	got, cleanup, err := proxyEnvironment(env)
	defer cleanup()
	if err != nil || strings.Join(got, "|") != strings.Join(env, "|") {
		t.Fatal("explicit proxy changed")
	}
}
func TestProxyBridgeRejectsPlainHTTP(t *testing.T) {
	endpoint, cleanup, err := startProxyBridge(func(context.Context, string, string) (net.Conn, error) {
		t.Error("unexpected dial")
		return nil, fmt.Errorf("unexpected")
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: time.Second}
	defer client.CloseIdleConnections()
	resp, err := client.Get(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 405 {
		t.Fatal(resp.StatusCode)
	}
}
