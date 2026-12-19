package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

func piResources() (string, string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	resources := filepath.Join(filepath.Dir(exe), "..", "Resources")
	binary := filepath.Join(resources, "pi", "pi")
	extension := filepath.Join(resources, "extensions", "tavily", "index.ts")
	if _, err = os.Stat(binary); err == nil {
		return binary, extension, nil
	}
	// Development uses the same pinned standalone build, never a Node-based pi on PATH.
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x64"
	}
	// Tests and go run may start from a package directory below the repository root.
	for {
		if _, err = os.Stat(filepath.Join(cwd, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(cwd)
		if parent == cwd {
			return "", "", errors.New("未找到 pi 资源；开发时请从 Faylum 仓库运行")
		}
		cwd = parent
	}
	binary = filepath.Join(cwd, ".cache", "pi-0.84.2-"+arch, "pi")
	extension = filepath.Join(cwd, "extensions", "tavily", "index.ts")
	if _, err = os.Stat(binary); err != nil {
		return "", "", errors.New("未找到 pi，请先运行 scripts/prepare-pi.sh")
	}
	return binary, extension, nil
}
