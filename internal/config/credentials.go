package config

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Credentials is the platform boundary for private user secrets.
// A Windows implementation must use user-scoped ACLs or the OS credential vault.
type Credentials interface {
	Get(Profile) (string, error)
	Set(Profile, string) error
}

type CredentialStore struct {
	path string
	mu   sync.Mutex
}

func NewCredentialStore(dir string) (*CredentialStore, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	if e := os.Chmod(dir, 0700); e != nil {
		return nil, e
	}
	return &CredentialStore{path: filepath.Join(dir, "credentials.json")}, nil
}

func Account(p Profile) string {
	ep, _ := endpoint(p.BaseURL)
	return fmt.Sprintf("%s-%x", p.ID, sha256.Sum256([]byte(ep)))
}
func (k *CredentialStore) read() (map[string]string, error) {
	values := map[string]string{}
	st, e := os.Lstat(k.path)
	if os.IsNotExist(e) {
		return values, nil
	}
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("密钥文件必须是权限为 0600 的普通文件")
	}
	b, e := os.ReadFile(k.path)
	if e != nil {
		return nil, errors.New("无法读取本地密钥文件")
	}
	if e = json.Unmarshal(b, &values); e != nil {
		return nil, errors.New("本地密钥文件格式错误")
	}
	if values == nil {
		values = map[string]string{}
	}
	return values, nil
}
func (k *CredentialStore) Get(p Profile) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	v, e := k.read()
	if e != nil {
		return "", e
	}
	return v[Account(p)], nil
}
func (k *CredentialStore) Set(p Profile, key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	v, e := k.read()
	if e != nil {
		return e
	}
	if key == "" {
		delete(v, Account(p))
	} else {
		v[Account(p)] = key
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(k.path), "credentials-*")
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
	return os.Rename(f.Name(), k.path)
}
