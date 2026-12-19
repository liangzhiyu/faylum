package pi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Exercise native npm installation without publishing a package or touching user pi state.
func TestNativeNpmPackage(t *testing.T) {
	binary := testBinary(t)
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("native npm package test requires npm")
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"package/package.json": `{"name":"faylum-test-native-package","version":"1.0.0","pi":{"extensions":["index.ts"]}}`,
		"package/index.ts":     `export default function(pi:any){throw Error("must not run during package management")}`,
	} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	hash := sha1.Sum(archive.Bytes())
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/package.tgz" {
			w.Write(archive.Bytes())
			return
		}
		if r.URL.Path != "/faylum-test-native-package" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"name": "faylum-test-native-package", "dist-tags": map[string]string{"latest": "1.0.0"}, "versions": map[string]any{"1.0.0": map[string]any{"name": "faylum-test-native-package", "version": "1.0.0", "dist": map[string]string{"tarball": server.URL + "/package.tgz", "shasum": hex.EncodeToString(hash[:])}}}})
	}))
	defer server.Close()
	t.Setenv("npm_config_registry", server.URL)
	t.Setenv("npm_config_cache", filepath.Join(t.TempDir(), "npm-cache"))
	t.Setenv("npm_config_audit", "false")
	t.Setenv("npm_config_fund", "false")
	dir := filepath.Join(t.TempDir(), "agent")
	os.MkdirAll(dir, 0700)
	helper, _ := filepath.Abs("../../../extensions/pi-settings/index.ts")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	source := "npm:faylum-test-native-package@1.0.0"
	state, err := ManagePackage(ctx, binary, dir, helper, PackageOperation{"install", source})
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Packages) != 1 || len(state.Extensions) != 1 {
		t.Fatalf("unexpected catalog: %+v", state)
	}
	installed := state.Packages[0].InstalledPath
	if _, err := os.Stat(filepath.Join(installed, "package.json")); err != nil {
		t.Fatal(err)
	}
	state, err = ManagePackage(ctx, binary, dir, helper, PackageOperation{"update", source})
	if err != nil || len(state.Packages) != 1 {
		t.Fatalf("update failed: %v", err)
	}
	state, err = ManagePackage(ctx, binary, dir, helper, PackageOperation{"remove", source})
	if err != nil || len(state.Packages) != 0 {
		t.Fatalf("remove failed: %v", err)
	}
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatalf("native npm remove left package directory: %v", err)
	}
}
