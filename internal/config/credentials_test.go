package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentials(t *testing.T) {
	dir := t.TempDir()
	k, e := NewCredentialStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	p := Profile{ID: "test", BaseURL: "https://example.com/v1"}
	for _, v := range []string{"one", "two", ""} {
		if e = k.Set(p, v); e != nil {
			t.Fatal(e)
		}
		got, e := k.Get(p)
		if e != nil || got != v {
			t.Fatal("roundtrip failed", e)
		}
	}
	st, _ := os.Stat(k.path)
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	st, _ = os.Stat(dir)
	if st.Mode().Perm() != 0700 {
		t.Fatal(st.Mode())
	}
	k.Set(p, "secret")
	p.BaseURL = "https://other.example/v1"
	if got, e := k.Get(p); e != nil || got != "" {
		t.Fatal("credential crossed endpoint boundary")
	}
}
func TestCredentialsRejectInsecureFiles(t *testing.T) {
	for _, symlink := range []bool{false, true} {
		t.Run(map[bool]string{true: "symlink", false: "permissions"}[symlink], func(t *testing.T) {
			dir := t.TempDir()
			k, _ := NewCredentialStore(dir)
			if symlink {
				target := filepath.Join(dir, "target")
				os.WriteFile(target, []byte("{}"), 0600)
				os.Symlink(target, k.path)
			} else {
				os.WriteFile(k.path, []byte("{}"), 0644)
			}
			if _, e := k.Get(Profile{}); e == nil {
				t.Fatal("insecure file accepted")
			}
		})
	}
}
