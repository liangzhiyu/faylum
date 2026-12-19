package pi

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Opt-in, credential-free probe using the actual packaged Bun runtime and the
// same system proxy bridge as model requests. HTTP errors still prove TLS works.
func TestSystemCertificateNetwork(t *testing.T) {
	if os.Getenv("FAYLUM_TEST_TLS_NETWORK") != "1" {
		t.Skip("opt-in public TLS probe")
	}
	binary := testBinary(t)
	for _, system := range []string{"0", "1"} {
		t.Run("system_ca_"+system, func(t *testing.T) {
			dir := t.TempDir()
			extension := filepath.Join(dir, "probe.ts")
			source := `export default function(pi){pi.on("session_start",(_,ctx)=>{void(async()=>{for(const url of ["https://chatgpt.com/backend-api/codex/responses","https://auth.openai.com/"]){try{const r=await fetch(url,{signal:AbortSignal.timeout(12000)});await r.body?.cancel();ctx.ui.notify("TLS_OK "+new URL(url).hostname+" "+r.status,"info")}catch(e){ctx.ui.notify("TLS_ERROR "+new URL(url).hostname+" "+String(e.message),"info")}}ctx.ui.notify("DONE","info")})()})}`
			if e := os.WriteFile(extension, []byte(source), 0600); e != nil {
				t.Fatal(e)
			}
			p, e := launch(binary, []string{"--mode", "rpc", "--no-session", "--no-extensions", "--no-skills", "--no-prompt-templates", "-e", extension}, append(os.Environ(), "PI_CODING_AGENT_DIR="+dir, "FAYLUM_SYSTEM_PROXY=1", "NODE_USE_SYSTEM_CA="+system), dir)
			if e != nil {
				t.Fatal(e)
			}
			defer p.stop()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			for {
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case v, ok := <-p.packets:
					if !ok {
						t.Fatal("probe exited")
					}
					if v.Method == "notify" {
						t.Log(v.Message.Text)
						if system == "1" && strings.HasPrefix(v.Message.Text, "TLS_ERROR") {
							t.Error("system trust request failed")
						}
						if v.Message.Text == "DONE" {
							return
						}
					}
				}
			}
		})
	}
}

func TestTLSSystemTrustEnvironment(t *testing.T) {
	env := []string{"NODE_EXTRA_CA_CERTS=/custom/ca.pem", "HTTPS_PROXY=http://localhost:1234"}
	got := tlsEnvironment(env)
	if len(got) != 3 || got[2] != "NODE_USE_SYSTEM_CA=1" {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(got[:2], env) {
		t.Fatal("custom trust configuration changed")
	}
	for _, choice := range []string{"0", "1"} {
		explicit := []string{"NODE_USE_SYSTEM_CA=" + choice}
		if !reflect.DeepEqual(tlsEnvironment(explicit), explicit) {
			t.Fatal("explicit trust policy changed")
		}
	}
	for _, v := range got {
		if strings.HasPrefix(v, "NODE_TLS_REJECT_UNAUTHORIZED=") {
			t.Fatal("TLS validation bypassed")
		}
	}
}
