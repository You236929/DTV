//go:build !android

package main

// initPlatform 在桌面平台是空实现：目录布局沿用 appdirs 的默认逻辑
// （Windows 的 %APPDATA%\\DTV、macOS 的 ~/Library/Application Support/DTV 等）。
func initPlatform() {}
