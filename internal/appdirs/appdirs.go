// Package appdirs 统一管理 DTV 在本机的目录布局。
package appdirs

import (
	"os"
	"path/filepath"
)

// mobileBase 是移动端（Android / iOS）的应用私有目录。
//
// 桌面端靠 os.UserConfigDir / os.UserCacheDir 定位；移动端这两个 API 在
// Android 上没有可写的 HOME，必须由 main 在启动时通过 SetMobileBase 注入
// getFilesDir()（Wails 的 application.Mobile.StoragePath()）。
var mobileBase string

// SetMobileBase 设置移动端私有根目录；传空字符串恢复桌面端行为。
func SetMobileBase(path string) {
	mobileBase = path
}

// ConfigDir 返回 %APPDATA%\DTV（窗口位置、用户配置等可漫游数据）。
//
// Android 上退化为 <filesDir>/config（应用私有目录，卸载即清除）。
func ConfigDir() string {
	if mobileBase != "" {
		return filepath.Join(mobileBase, "config")
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	return filepath.Join(base, "DTV")
}

// LocalAppData 返回 %LOCALAPPDATA%\DTV（缓存、日志、WebView2 数据等本机数据）。
//
// Android 上退化为 <filesDir>/cache。
func LocalAppData() string {
	if mobileBase != "" {
		return filepath.Join(mobileBase, "cache")
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = "."
	}
	return filepath.Join(base, "DTV")
}

// ImageCacheDir 返回图片代理的磁盘缓存目录。
func ImageCacheDir() string {
	return filepath.Join(LocalAppData(), "image-cache")
}

// LogsDir 返回日志目录。
func LogsDir() string {
	return filepath.Join(LocalAppData(), "logs")
}

// WebView2Dir 返回 WebView2 用户数据目录（避免写入漫游配置）。
func WebView2Dir() string {
	return filepath.Join(LocalAppData(), "WebView2")
}

// Ensure 创建目录（已存在时忽略）。
func Ensure(path string) string {
	_ = os.MkdirAll(path, 0o755)
	return path
}
