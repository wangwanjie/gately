package rclone

import (
	"context"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wangwanjie/gately/internal/binstall"
)

// releaseRepo 是 rclone 的 GitHub 仓库。
const releaseRepo = "rclone/rclone"

// assetName 返回发布版本 tag（如 v1.76.0）在平台 p 上的压缩包名。
// rclone 的发布包为 zip，名称形如 rclone-v1.76.0-linux-arm-v7.zip，macOS 写作 osx。
func assetName(tag string, p binstall.Platform) (string, error) {
	var osName string
	switch p.OS {
	case "linux", "windows", "freebsd":
		osName = p.OS
	case "darwin":
		osName = "osx"
	default:
		return "", binstall.Unsupported("rclone 没有提供 %s 的程序", p)
	}
	var arch string
	switch p.Arch {
	case "amd64", "arm64", "386":
		arch = p.Arch
	case "arm":
		switch p.ARM {
		case "6":
			arch = "arm-v6"
		case "5":
			arch = "arm"
		default:
			arch = "arm-v7"
		}
	case "mips", "mipsle":
		if p.OS != "linux" {
			return "", binstall.Unsupported("rclone 没有提供 %s 的程序", p)
		}
		arch = p.Arch
	default:
		return "", binstall.Unsupported("rclone 没有提供 %s 的程序", p)
	}
	// 官方只发布这些组合：macOS 只有 amd64 与 arm64，Windows 没有 arm 与 mips
	switch osName {
	case "osx":
		if arch != "amd64" && arch != "arm64" {
			return "", binstall.Unsupported("rclone 没有提供 %s 的程序", p)
		}
	case "windows":
		if arch != "amd64" && arch != "arm64" && arch != "386" {
			return "", binstall.Unsupported("rclone 没有提供 %s 的程序", p)
		}
	}
	return "rclone-" + tag + "-" + osName + "-" + arch + ".zip", nil
}

// versionRe 取 `rclone version` 输出第一行的版本号，例如 “rclone v1.76.0”。
var versionRe = regexp.MustCompile(`(?m)^rclone v?(\d+\.\d+\.\d+\S*)`)

// installSpec 描述 rclone 的在线安装。
func installSpec() binstall.Spec {
	return binstall.Spec{
		Key:   ID,
		Name:  "rclone",
		Files: []string{binName},
		Check: func(p binstall.Platform) error {
			_, err := assetName("v0.0.0", p)
			return err
		},
		Resolve: func(ctx context.Context, client *http.Client, p binstall.Platform, version string) (*binstall.Release, error) {
			if _, err := assetName("v0.0.0", p); err != nil {
				return nil, err
			}
			rel, err := binstall.FetchGitHubRelease(ctx, client, releaseRepo, version)
			if err != nil {
				return nil, err
			}
			name, err := assetName(rel.TagName, p)
			if err != nil {
				return nil, err
			}
			return binstall.GitHubAssetRelease(ctx, client, rel, strings.TrimPrefix(rel.TagName, "v"), name, "SHA256SUMS")
		},
		Probe: func(path string) (string, error) {
			return binstall.ProbeOutput(path, versionRe, "version")
		},
	}
}

// newInstaller 创建 rclone 的安装器，安装或回滚后用新程序重启已启用的挂载点。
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
			// 让设置页重新探测版本，并用新程序重启挂载点
			m.versionPath = ""
			m.restartAllLocked()
		},
	})
}

// ProgramInstallers 返回模块托管的程序安装器，供 Gately 自动检查更新时一并检查托管程序。
func (m *Module) ProgramInstallers() []*binstall.Installer {
	return []*binstall.Installer{m.install}
}
