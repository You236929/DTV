// Command overlaygen 生成 Android 构建所需的 Go overlay。
//
// 为什么需要 overlay：Android 上 Go 以 -buildmode=c-shared 编成 libwails.so，
// 这种模式下 main() 不会被自动调用，必须有人在 init() 里把 main 注册给
// Wails。overlay 把一份只含 init() 的 main_android.gen.go 虚拟地注入到
// 项目根包，好处是仓库里不用常驻一个 //go:build android 的文件。
//
// 上游 Wails 由 `wails3 android overlay:gen` 提供同样的能力，但那段逻辑
// 只依赖模板文件与路径，和 GUI 无关。这里自带一份实现，让 Android 构建
// 不必为了一个 JSON 去安装需要 GTK/WebKit 头文件的 wails3 CLI。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const genSource = `//go:build android

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func init() {
	// c-shared 构建模式下 main() 不会自动执行，交给 Wails 在 Android 初始化时调用。
	application.RegisterAndroidMain(main)
}
`

func main() {
	out := flag.String("out", "build/android/overlay.json", "写入 overlay.json 的路径")
	flag.Parse()

	absOut, err := filepath.Abs(*out)
	if err != nil {
		fail(err)
	}
	// overlay.json 位于 <root>/build/android/，因此项目根是它的上三级目录。
	root := filepath.Dir(filepath.Dir(filepath.Dir(absOut)))
	// 生成目录用 _gen：Go 工具链会跳过以 _ 开头的目录，`go build ./...`
	// 因此不会把这份只在 android 标签下有效的文件当成普通包。
	genDir := filepath.Join(filepath.Dir(absOut), "_gen")
	if err := os.MkdirAll(genDir, 0o755); err != nil {
		fail(err)
	}

	genPath := filepath.Join(genDir, "main_android.gen.go")
	if err := os.WriteFile(genPath, []byte(genSource), 0o644); err != nil {
		fail(err)
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		fail(err)
	}
	virtual := filepath.Join(absRoot, "main_android.gen.go")
	absGen, err := filepath.Abs(genPath)
	if err != nil {
		fail(err)
	}

	payload := map[string]map[string]string{
		"Replace": {virtual: absGen},
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(absOut, append(data, '\n'), 0o644); err != nil {
		fail(err)
	}

	fmt.Printf("android overlay 已生成：%s -> %s\n", virtual, absGen)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "overlaygen:", err)
	os.Exit(1)
}
