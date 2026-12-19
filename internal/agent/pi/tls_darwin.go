package pi

import "strings"

// Bun's standalone runtime does not enable the macOS trust store by default.
// Use certificates already trusted by the OS, preserving TLS verification and
// explicit caller choices (including NODE_EXTRA_CA_CERTS).
func tlsEnvironment(env []string) []string {
	for _, entry := range env {
		if name, _, ok := strings.Cut(entry, "="); ok && name == "NODE_USE_SYSTEM_CA" {
			return env
		}
	}
	return append(env, "NODE_USE_SYSTEM_CA=1")
}
