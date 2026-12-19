package main

import (
	"log"
	"os"
	"runtime"

	"faylum/internal/app"
)

// AppKit must run on the initial OS thread.
func init() { runtime.LockOSThread() }
func main() {
	if err := app.Run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
