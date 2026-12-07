<div align="center">
  <img src="images/icon.png" alt="DTV" width="128">
  <h1>DTV</h1>
  <p>基于 Wails v3 的跨平台斗鱼、虎牙、抖音、bilibili直播桌面客户端</p>
</div>

<p align="center">
  <a href="https://apps.microsoft.com/detail/9mt8kdt169xf?referrer=appbadge&mode=direct">
    <img src="https://get.microsoft.com/images/en-us%20dark.svg" width="200" alt="Download DTV from Microsoft Store">
  </a>
</p>

## 说明

> 移动端：本仓库已内置 Android 目标（`build/android/`，包名 `com.dtv.app`），
> 执行 `wails3 task android:package` 即可得到 APK。历史上独立的移动端项目
> [`dtv_mobile`](https://github.com/chen-zeong/dtv_mobile) 仍然可用。

1. 本项目基于 Wails v3 开发，体积小，占用率低，实测可以在双核、4GB内存的电脑上流畅运行
2. 平台接口可能有访问频率限制，过于频繁的请求会触发验证码校验，建议合理使用搜索功能
3. 本项目仅供学习编程目的使用，未进行任何逆向工程
4. 本项目所有的直播版权都归属各个平台

### 支持平台

| 平台       | 直播流 | 弹幕  | 搜索   |
| -------- | --- | --- | ---- |
| 斗鱼       | ✅   | ✅   | ✅    |
| 虎牙       | ✅   | ✅   | ✅    |
| bilibili | ✅   | ✅   | ✅    |
| 抖音       | ✅   | ✅   | 仅房间号 |

## 功能

- 📺 平台支持：支持斗鱼、虎牙、bilibili、抖音直播
- 💬 弹幕显示：实时显示直播间弹幕，只显示聊天弹幕，不显示礼物等其他类型弹幕
- ⭐ 主播收藏：支持收藏喜欢的主播，支持收藏列表手动拖拽排序
- 🔁 数据同步：支持局域网一键同步或者json文件手动同步，可以与桌面端或者移动端同步数据
- 📋 支持平台：Mac(Intel+Arm)，Windows(Win7需要自行安装Webview2)，Linux(包括Ubuntu和各类发行版)，Android(7.0+，arm64-v8a / armeabi-v7a / x86_64)
- 🌓 主题切换：支持明暗主题切换

## Android 构建

Android 目标复用同一份 Go 后端与 React 前端：Go 以 `-buildmode=c-shared`
编成 `libwails.so`，由 Gradle 工程里的 `MainActivity` 用 WebView 承载，
资源经 `WebViewAssetLoader` 进程内提供（不起本地端口）。

### 本地构建

前置：Android SDK（platform 35、build-tools 35、NDK 26.3）、JDK 21、
Go 1.26、pnpm，以及 `ANDROID_HOME` / `ANDROID_NDK_HOME`。

```bash
# 装依赖（检查 SDK/NDK/JDK，缺什么会提示）
wails3 task android:install:deps

# 调试包：编当前主机 ABI（模拟器是 x86_64，真机是 arm64）
wails3 task android:build
wails3 task android:assemble:apk      # -> bin/dtv.apk
wails3 task android:run               # 模拟器安装并启动
wails3 task android:run:device        # 第一台连接的实体机

# 发布包：arm64（覆盖绝大多数真机）
wails3 task android:package
# 32 位真机（armeabi-v7a）
wails3 task android:package ARCH=arm
# 通用包：arm64-v8a + armeabi-v7a + x86_64 打在一个 APK 里
wails3 task android:package:fat
```

APK 默认用 debug keystore 签名，只适合测试分发；上架/正式分发时设置
`ANDROID_KEYSTORE_FILE`、`ANDROID_KEYSTORE_PASSWORD`、`ANDROID_KEY_ALIAS`、
`ANDROID_KEY_PASSWORD` 再执行 `android:package`。

### CI

`.github/workflows/android.yml` 在 tag（`v*` / 数字开头）或手动触发时构建，
产物命名为 `DTV-<version>-android-<variant>.apk` 并上传；tag 构建会附加到
对应 GitHub Release。若在仓库 Secrets 里配置 `ANDROID_KEYSTORE_BASE64`
（keystore 的 base64）、`ANDROID_KEYSTORE_PASSWORD`、`ANDROID_KEY_ALIAS`、
`ANDROID_KEY_PASSWORD`，release 包会用你自己的证书签名。

### 与桌面端的差异

- 窗口位置/尺寸、最大化、多实例、菜单与托盘在 Android 上不生效（系统全屏）。
- 保存文件对话框不可用：配置导出改为写入应用私有目录并调起系统分享；
  导入仍可用系统文件选择器（SAF）。
- 直播直链与局域网同步走 http，WebView 已放行明文流量；应用清单也声明了
  `INTERNET`、`WAKE_LOCK` 等权限。
- ABI：默认打 `arm64-v8a`；`android:package:fat` 与 `bundle:fat` 额外包含
  `armeabi-v7a`（32 位 ARM，`GOARCH=arm GOARM=7`）和 `x86_64`（模拟器）。

## 软件截图



<div align="center">
  <p>日间模式</p>
  <img src="images/iShot_light.webp" alt="win-日间模式" style="width: 100%; max-width: 800px; display: block; margin-left: auto; margin-right: auto;">
</div>

<br>

<div align="center">
  <p>夜间模式</p>
  <img src="images/iShot_dark.webp" alt="mac-夜间模式" style="width: 100%; max-width: 800px; display: block; margin-left: auto; margin-right: auto;">
</div>

<br>

<div align="center">
  <p>日间模式 - 播放器页面</p>
  <img src="images/iShot_light2.webp" alt="日间模式播放器页面" style="width: 100%; max-width: 800px; display: block; margin-left: auto; margin-right: auto;">
</div>

<br>

## 安装方式

可以在 [release](https://github.com/chen-zeong/DTV/releases) 目录下载对应系统的安装包, 也可以通过源码编译安装

## 编译

```bash
# 前置：Go 1.26+、Node 20+、pnpm，以及 Wails v3 CLI
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0

# 克隆项目
git clone https://github.com/chen-zeong/DTV.git
cd DTV

# 安装依赖
cd frontend && pnpm install && cd ..

# 开发调试
wails3 dev

# 打包构建
wails3 build
wails3 package

# macOS：arm64 / Intel 两个版本
wails3 task darwin:package ARCH=arm64
wails3 task darwin:create:dmg
wails3 task darwin:package ARCH=amd64
wails3 task darwin:create:dmg

# Windows：先构建 exe，再用 WiX v3 打包 MSI
wails3 build SIGN_ENABLED=false
wails3 task windows:msi WIX_BIN="C:\path\to\wix314"
```

## 参考

- 斗鱼直播流获取参考了 [@wbt5/real-url](https://github.com/wbt5/real-url)  
- 抖音弹幕参考了[@saermart/DouyinLiveWebFetcher](https://github.com/saermart/DouyinLiveWebFetcher)
- 虎牙参考了https://github.com/liuchuancong/pure_live https://github.com/ihmily/DouyinLiveRecorder
- b站弹幕参考了https://github.com/xfgryujk/blivedm
