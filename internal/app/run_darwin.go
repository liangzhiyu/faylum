package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/egoist/mygo"

	piagent "faylum/internal/agent/pi"
	"faylum/internal/config"
	"faylum/internal/paths"
	"faylum/internal/pistore"
	"faylum/internal/ui"
)

// Run starts the macOS application on the locked main OS thread.
func Run() error {
	dir, e := paths.State()
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	lock, e := os.OpenFile(filepath.Join(dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		connection, err := net.DialTimeout("unix", filepath.Join(dir, "instance.sock"), time.Second)
		if err != nil {
			return errors.New("Faylum 已在运行，请使用菜单栏或快捷键打开")
		}
		defer connection.Close()
		connection.SetDeadline(time.Now().Add(time.Second))
		_, err = connection.Write([]byte("show"))
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	path := filepath.Join(dir, "config.json")
	c, e := config.Load(path)
	if e != nil {
		return fmt.Errorf("读取配置失败，文件 %s：%w", path, e)
	}
	k, e := config.NewCredentialStore(dir)
	if e != nil {
		return e
	}
	binary, extension, e := piResources()
	if e != nil {
		return e
	}
	sharedDir, e := pistore.Directory()
	if e != nil {
		return e
	}
	shared := &pistore.Store{Dir: sharedDir}
	if e = shared.Migrate(dir, extension, c, k); e != nil {
		return fmt.Errorf("迁移 pi 配置失败：%w", e)
	}
	if e = shared.InstallPreinstalled(filepath.Dir(filepath.Dir(extension))); e != nil {
		return fmt.Errorf("安装预装扩展失败：%w", e)
	}
	c, e = shared.Load(c)
	if e != nil {
		return e
	}
	if e = shared.ArchiveLegacy(dir); e != nil {
		return e
	}
	if e = pistore.DesktopSave(path, c); e != nil {
		return e
	}
	backend := piagent.New(binary, sharedDir, extension)
	a := &app{config: c, path: path, keys: shared, shared: shared, piBinary: binary, piSettings: filepath.Join(filepath.Dir(filepath.Dir(extension)), "pi-settings", "index.ts"), backend: backend, auth: piagent.NewAuth(binary, sharedDir, filepath.Join(filepath.Dir(filepath.Dir(extension)), "codex-auth", "index.ts"))}
	defer a.auth.Cancel()
	defer a.cancelPackageOperation()
	defer func() { _ = a.stop(); _ = backend.Close() }()
	assets, e := fs.Sub(ui.Assets, "web")
	if e != nil {
		return e
	}
	mygo.SetFrontend(assets)
	mygo.App.SetName("Faylum")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.BindAs("Faylum", &desktopService{a})
	var startupErr error
	mygo.App.WhenReady(func() {
		preferredLanguages = mygo.App.PreferredLanguages()
		if startupErr = a.setupDesktop(); startupErr != nil {
			mygo.App.Quit()
		}
	})
	socket := filepath.Join(dir, "instance.sock")
	_ = os.Remove(socket)
	listener, e := net.Listen("unix", socket)
	if e != nil {
		return e
	}
	defer listener.Close()
	defer os.Remove(socket)
	if e = os.Chmod(socket, 0600); e != nil {
		return e
	}
	go func() {
		for {
			connection, e := listener.Accept()
			if e != nil {
				return
			}
			connection.SetReadDeadline(time.Now().Add(time.Second))
			data, _ := io.ReadAll(io.LimitReader(connection, 4))
			connection.Close()
			if string(data) == "show" {
				mygo.RunOnMain(a.show)
			}
		}
	}()
	if err := mygo.App.Run(); err != nil {
		return err
	}
	return startupErr
}
