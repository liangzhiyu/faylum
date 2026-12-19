package pi

import (
	"context"
	"encoding/json"
	"errors"
	"faylum/internal/i18n"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativePackageLifecycle(t *testing.T) {
	binary := testBinary(t)
	helper, _ := filepath.Abs("../../../extensions/pi-settings/index.ts")
	root := t.TempDir()
	dir := filepath.Join(root, "agent")
	pkg := filepath.Join(root, "test-package")
	for _, p := range []string{dir, pkg} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	manifest := `{"name":"faylum-test-package","version":"1.0.0","pi":{"extensions":["index.ts"]}}`
	os.WriteFile(filepath.Join(pkg, "package.json"), []byte(manifest), 0600)
	os.WriteFile(filepath.Join(pkg, "index.ts"), []byte(`export default function(pi:any){throw Error("Should never load user extensions in settings helper")}`), 0600)
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"dark","packages":[],"extensions":[]}`), 0600)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	state, err := ManagePackage(ctx, binary, dir, helper, PackageOperation{"install", pkg})
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Packages) != 1 || state.Packages[0].InstalledPath != pkg || len(state.Extensions) != 1 {
		t.Fatalf("unexpected installed catalog: %+v", state)
	}
	source := state.Packages[0].Source
	state, err = InspectResources(ctx, binary, dir, helper, nil)
	if err != nil || len(state.Packages) != 1 {
		t.Fatalf("install not persisted: %+v %v", state, err)
	}
	disabled := false
	state, err = InspectResources(ctx, binary, dir, helper, []ResourceChange{{Path: filepath.Join(pkg, "index.ts"), Enabled: &disabled}})
	if err != nil || state.Extensions[0].Enabled {
		t.Fatalf("disable failed: %+v %v", state, err)
	}
	state, err = ManagePackage(ctx, binary, dir, helper, PackageOperation{"update", source})
	if err != nil || len(state.Packages) != 1 || state.Extensions[0].Enabled {
		t.Fatalf("update changed filters: %+v %v", state, err)
	}
	state, err = ManagePackage(ctx, binary, dir, helper, PackageOperation{"remove", source})
	if err != nil || len(state.Packages) != 0 || len(state.Extensions) != 0 {
		t.Fatalf("remove not persisted: %+v %v", state, err)
	}
	if _, err = os.Stat(filepath.Join(pkg, "index.ts")); err != nil {
		t.Fatal("local source deleted", err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	var settings map[string]any
	json.Unmarshal(data, &settings)
	if settings["theme"] != "dark" {
		t.Fatal("unrelated settings overwritten")
	}
	_, err = ManagePackage(ctx, binary, dir, helper, PackageOperation{"install", filepath.Join(root, "missing")})
	if err == nil {
		t.Fatal("missing package accepted")
	}
	state, err = InspectResources(ctx, binary, dir, helper, nil)
	if err != nil || len(state.Packages) != 0 {
		t.Fatal("failed install persisted", err)
	}
}

func TestPackageValidation(t *testing.T) {
	for _, op := range []PackageOperation{{"install", ""}, {"invalid", "foo"}, {"remove", "a\nb"}} {
		if _, err := ManagePackage(context.Background(), "", "", "", op); err == nil {
			t.Fatal("accepted", op)
		}
	}
}

func TestNativePackageCancellationAndMissingCommand(t *testing.T) {
	binary := testBinary(t)
	helper, _ := filepath.Abs("../../../extensions/pi-settings/index.ts")
	dir := filepath.Join(t.TempDir(), "agent")
	os.MkdirAll(dir, 0700)
	settings := filepath.Join(dir, "settings.json")
	os.WriteFile(settings, []byte(`{"npmCommand":["/nonexistent/faylum-package-test"]}`), 0600)
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	_, err := ManagePackage(ctx, binary, dir, helper, PackageOperation{"install", "npm:faylum-package-test"})
	var localized *i18n.Error
	if !errors.As(err, &localized) || localized.Key != "packages.error.dependency" {
		t.Fatalf("missing dependency not classified: %v", err)
	}
	marker := filepath.Join(dir, "started")
	script := filepath.Join(dir, "slow-package-manager.sh")
	os.WriteFile(script, []byte("#!/bin/sh\ntouch \"$FAYLUM_TEST_PACKAGE_MARKER\"\nsleep 30\n"), 0700)
	t.Setenv("FAYLUM_TEST_PACKAGE_MARKER", marker)
	data, _ := json.Marshal(map[string]any{"npmCommand": []string{"/bin/sh", script}})
	os.WriteFile(settings, data, 0600)
	running, cancel := context.WithCancel(ctx)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := ManagePackage(running, binary, dir, helper, PackageOperation{"install", "npm:faylum-package-test"})
		result <- err
	}()
	deadline := time.Now().Add(4 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("package command did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("cancellation did not stop package process")
	}
	state, err := InspectResources(ctx, binary, dir, helper, nil)
	if err != nil || len(state.Packages) > 0 {
		t.Fatal("cancelled operation registered package", err)
	}
}
