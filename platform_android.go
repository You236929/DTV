//go:build android

package main

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"dtv/internal/appdirs"
)

// initPlatform 在 Android 上做启动前的平台适配。
//
// 必须在 logging.Setup() 之前调用：日志目录依赖 appdirs，而 Android 上
// os.UserConfigDir / os.UserCacheDir 都拿不到可写目录（HOME 不可写）。
// Wails 通过 JNI 暴露 getFilesDir()，这里把它注入 appdirs 作为根目录。
func initPlatform() {
	base := application.Mobile.StoragePath()
	if base == "" {
		// 极少数情况下桥还没就绪（例如被工具链以非 cgo 方式加载），
		// 退回系统临时目录，保证应用仍能启动，只是配置不持久。
		base = filepath.Join(os.TempDir(), "dtv")
	}
	appdirs.SetMobileBase(base)
	slog.Debug("Android 私有目录已就绪", "dir", base)
}
