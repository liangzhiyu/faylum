//go:build !darwin

package pi

func proxyEnvironment(env []string) ([]string, func(), error) { return env, func() {}, nil }
