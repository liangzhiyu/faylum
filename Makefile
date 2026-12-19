.PHONY: test vet fmt-check check ui-check desktop-check build run release package clean clean-intermediates

test:
	go test ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }

check: fmt-check test vet
	python3 -B scripts/check-release-test.py

ui-check:
	swift scripts/check-ui.swift first-install
	swift scripts/check-ui.swift submit
	swift scripts/check-ui.swift settings
	swift scripts/check-ui.swift reading
	swift scripts/check-ui.swift activity
	swift scripts/check-ui.swift navigation
	swift scripts/check-ui.swift extensions
	swift scripts/check-ui.swift packages
	swift scripts/check-ui.swift copy
	swift scripts/check-ui.swift extension-details

desktop-check:
	./scripts/prepare-pi.sh
	go run scripts/check-desktop.go

build:
	./scripts/build.sh

run:
	./scripts/prepare-pi.sh
	go run ./cmd/faylum

release:
	./scripts/release-macos.sh

# Generated build output only; user data and the downloaded runtime stay intact.
clean:
	rm -rf dist

# Keep packaged installers, release archives and local development settings.
clean-intermediates:
	rm -rf dist/Faylum.app dist/Faylum.app.previous .cache/pi-[0-9]*-arm64 .cache/pi-[0-9]*-x64

package: build
	./scripts/package-dev.sh
