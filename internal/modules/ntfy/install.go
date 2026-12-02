package ntfy

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/binstall"
	"github.com/wangwanjie/gately/internal/proc"
)

// releaseRepo 是 ntfy 的 GitHub 仓库。
const releaseRepo = "binwiederhier/ntfy"

// assetName 返回版本 ver（不带 v）在平台 p 上的发布包名。
// 发布包为 tar.gz（Windows 为 zip），macOS 是同时含 amd64 与 arm64 的通用程序。
func assetName(ver string, p binstall.Platform) (string, error) {
	switch p.OS + "/" + p.Arch {
	case "linux/amd64", "linux/arm64":
		return "ntfy_" + ver + "_linux_" + p.Arch + ".tar.gz", nil
	case "linux/arm":
		if p.ARM == "6" {
			return "ntfy_" + ver + "_linux_armv6.tar.gz", nil
		}
		// ARMv5 没有对应程序，按 ARMv7 提供时无法运行，需要明确拒绝
		if p.ARM == "5" {
			return "", binstall.Unsupported("ntfy 没有提供 ARMv5 的程序")
		}
		return "ntfy_" + ver + "_linux_armv7.tar.gz", nil
	case "darwin/amd64", "darwin/arm64":
		// macOS 发布包只含客户端命令（publish、subscribe），不含 serve，无法托管服务端
		return "", binstall.Unsupported("ntfy 的 macOS 发布包只含客户端，不含服务端，请在 Linux、Windows 或 Docker 中运行")
	case "windows/amd64":
		return "ntfy_" + ver + "_windows_amd64.zip", nil
	}
	return "", binstall.Unsupported("ntfy 没有提供 %s 的程序", p)
}

// versionRe 取 `ntfy --version` 输出中的版本号，例如 “ntfy version v2.38.3”。
var versionRe = regexp.MustCompile(`(?m)ntfy version v?(\d+\.\d+\.\d+)`)

// installSpec 描述 ntfy 的在线安装。
func installSpec() binstall.Spec {
	return binstall.Spec{
		Key:   ID,
		Name:  "ntfy",
		Files: []string{binName},
		Check: func(p binstall.Platform) error {
			_, err := assetName("0.0.0", p)
			return err
		},
		Resolve: func(ctx context.Context, client *http.Client, p binstall.Platform, version string) (*binstall.Release, error) {
			if _, err := assetName("0.0.0", p); err != nil {
				return nil, err
			}
			rel, err := binstall.FetchGitHubRelease(ctx, client, releaseRepo, version)
			if err != nil {
				return nil, err
			}
			ver := strings.TrimPrefix(rel.TagName, "v")
			name, _ := assetName(ver, p)
			return binstall.GitHubAssetRelease(ctx, client, rel, ver, name)
		},
		Probe: func(path string) (string, error) {
			ver, err := binstall.ProbeOutput(path, versionRe, "--version")
			if err != nil {
				return ver, err
			}
			// 只含客户端的程序（例如 macOS 发布包）没有 serve 命令，视为无法使用
			out, _ := proc.Output(5*time.Second, path, []string{"serve", "--help"}, nil)
			if strings.Contains(string(out), "No help topic") {
				return ver, errors.New("该 ntfy 程序不含服务端（serve 命令）")
			}
			return ver, nil
		},
	}
}

// newInstaller 创建 ntfy 的安装器，安装或回滚后用新程序重启服务。
func (m *Module) newInstaller() *binstall.Installer {
	return binstall.New(installSpec(), binstall.Options{
		BinDir: filepath.Join(m.store.Dir(), "bin"),
		Logs:   m.logs,
		Client: func() *http.Client { return m.client() },
		GetProxy: func() string {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.cfg.Install.Proxy
		},
		SetProxy: func(proxy string) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			old := m.cfg.Install
			m.cfg.Install.Proxy = proxy
			if err := m.saveLocked(); err != nil {
				m.cfg.Install = old
				return err
			}
			return nil
		},
		OnChange: func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.versionPath = ""
			m.applyLocked()
		},
	})
}

// ProgramInstallers 返回模块托管的程序安装器，供 Gately 自动检查更新时一并检查托管程序。
func (m *Module) ProgramInstallers() []*binstall.Installer {
	return []*binstall.Installer{m.install}
}
