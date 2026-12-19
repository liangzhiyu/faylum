//go:build !darwin

package pi

func tlsEnvironment(env []string) []string { return env }
