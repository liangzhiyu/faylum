// Package pistore adapts Faylum settings to pi's shared user data files.
package pistore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func Directory() (string, error) {
	if d := os.Getenv("PI_CODING_AGENT_DIR"); d != "" {
		return filepath.Abs(d)
	}
	home, e := os.UserHomeDir()
	return filepath.Join(home, ".pi", "agent"), e
}
func read(path string) (map[string]json.RawMessage, error) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return map[string]json.RawMessage{}, nil
	}
	if e != nil {
		return nil, e
	}
	var d map[string]json.RawMessage
	e = json.Unmarshal(b, &d)
	if d == nil && e == nil {
		e = errors.New("pi configuration must be an object")
	}
	return d, e
}
func atomic(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".faylum-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

// pi uses proper-lockfile's <file>.lock directory protocol. Keep edits short;
// never break an existing lock, even if another process appears unresponsive.
func update(path string, fn func(map[string]json.RawMessage) error) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	if st, e := os.Lstat(path); e == nil && !st.Mode().IsRegular() {
		return errors.New("pi configuration must be a regular file")
	}
	until := time.Now().Add(3 * time.Second)
	for {
		e := os.Mkdir(path+".lock", 0700)
		if e == nil {
			break
		}
		if !os.IsExist(e) || time.Now().After(until) {
			return errors.New("pi configuration is busy; retry after the other operation finishes")
		}
		time.Sleep(25 * time.Millisecond)
	}
	defer os.Remove(path + ".lock")
	d, e := read(path)
	if e != nil {
		return e
	}
	if e = fn(d); e != nil {
		return e
	}
	b, e := json.MarshalIndent(d, "", "  ")
	if e != nil {
		return e
	}
	return atomic(path, b)
}
func raw(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
func decode[T any](d map[string]json.RawMessage, k string, fallback T) T {
	if b, ok := d[k]; ok {
		_ = json.Unmarshal(b, &fallback)
	}
	return fallback
}
