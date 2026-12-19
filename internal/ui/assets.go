// Package ui contains the embedded interface and safe Markdown renderer.
package ui

import "embed"

// Assets contains the frontend files served by the mygo://localhost origin.
//
//go:embed web/*
var Assets embed.FS
