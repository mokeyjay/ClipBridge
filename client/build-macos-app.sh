#!/usr/bin/env bash
# 构建 macOS 客户端为 .app 包。系统级通知要求以带 bundle identifier 的 .app 运行，
# 裸二进制无法发送系统通知。本脚本编译前端 + Go，并组装 ClipBridge.app。
#
# 用法：在 client/ 目录执行  ./build-macos-app.sh
# 产物：client/bin/ClipBridge.app  （用 `open client/bin/ClipBridge.app` 启动）
#
# 可选环境变量（CI 发布时使用，本地默认无需设置）：
#   APP_VERSION   版本号（Release 流水线传入 git tag，如 v1.0），注入二进制与 Info.plist；默认 dev
#   TARGET_ARCH   目标架构：arm64 | amd64 | universal；默认当前机器架构
#   SKIP_FRONTEND 非空则跳过前端构建（前端已在外部构建好时使用）
set -euo pipefail

cd "$(dirname "$0")"
APP="bin/ClipBridge.app"
BUNDLE_ID="moe.mok.clipbridge"
APP_VERSION="${APP_VERSION:-dev}"
TARGET_ARCH="${TARGET_ARCH:-$(go env GOARCH)}"
# 最低支持的 macOS 版本：同时用于 cgo 编译目标与 Info.plist 的 LSMinimumSystemVersion
MACOS_MIN_VERSION="13.0"
# Info.plist 只接受点分数字：去掉前导 v 与预发布后缀；dev 等非数字版本记为 0.0.0。
PLIST_VERSION="${APP_VERSION#v}"
PLIST_VERSION="${PLIST_VERSION%%-*}"
[[ "$PLIST_VERSION" =~ ^[0-9]+(\.[0-9]+)*$ ]] || PLIST_VERSION="0.0.0"

if [ -z "${SKIP_FRONTEND:-}" ]; then
  echo "==> 构建前端"
  (cd frontend && npm install --silent && npm run build)
else
  echo "==> 跳过前端构建（SKIP_FRONTEND）"
fi

echo "==> 编译 Go 二进制（arch=${TARGET_ARCH}, version=${APP_VERSION}）"
# darwin 剪贴板适配依赖 cgo（Cocoa），编译必须开启 CGO
# -s -w 去掉符号表与 DWARF 调试信息，可减小约 1/3 体积（与 Windows 构建保持一致）
LDFLAGS="-s -w -X main.version=${APP_VERSION}"
# clang 默认以本机系统版本为编译目标，不显式指定会导致产物在旧版 macOS 上无法运行。
# 写进 CGO_CFLAGS/CGO_LDFLAGS（而非仅 MACOSX_DEPLOYMENT_TARGET），可让 Go 构建缓存随之失效；
# 显式设置 CGO_CFLAGS 会覆盖 Go 默认的 "-O2 -g"，故一并保留。
export CGO_CFLAGS="-O2 -g -mmacosx-version-min=${MACOS_MIN_VERSION}"
export CGO_LDFLAGS="-mmacosx-version-min=${MACOS_MIN_VERSION}"
# Wails beta 起 WKWebView 透明（drawsBackground）属于私有 API，需 private_mac_apis 标签才编入；
# 缺少该标签时 WebView 不透明，会盖住 Liquid Glass 背板。
GO_TAGS="private_mac_apis"
build_arch() {
  # 按指定架构编译单架构二进制到 $1（-trimpath 去除本机路径，产物可复现且更小）
  CGO_ENABLED=1 GOOS=darwin GOARCH="$2" go build -trimpath -tags "${GO_TAGS}" -ldflags "${LDFLAGS}" -o "$1" .
}
mkdir -p bin
if [ "$TARGET_ARCH" = "universal" ]; then
  build_arch bin/clipbridge-arm64 arm64
  build_arch bin/clipbridge-amd64 amd64
  lipo -create -output bin/clipbridge bin/clipbridge-arm64 bin/clipbridge-amd64
  rm -f bin/clipbridge-arm64 bin/clipbridge-amd64
else
  build_arch bin/clipbridge "$TARGET_ARCH"
fi

echo "==> 组装 $APP"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp bin/clipbridge "$APP/Contents/MacOS/clipbridge"

# 尝试用 logo.png 生成 .icns（需要 sips/iconutil；失败则跳过，不影响通知）。
if command -v sips >/dev/null && command -v iconutil >/dev/null; then
  ICONSET="$(mktemp -d)/icon.iconset"
  mkdir -p "$ICONSET"
  for sz in 16 32 64 128 256 512; do
    sips -z $sz $sz assets/logo.png --out "$ICONSET/icon_${sz}x${sz}.png" >/dev/null 2>&1 || true
    sips -z $((sz*2)) $((sz*2)) assets/logo.png --out "$ICONSET/icon_${sz}x${sz}@2x.png" >/dev/null 2>&1 || true
  done
  iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/icon.icns" >/dev/null 2>&1 || true
fi

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>剪驿</string>
  <key>CFBundleDisplayName</key><string>剪驿</string>
  <key>CFBundleIdentifier</key><string>${BUNDLE_ID}</string>
  <key>CFBundleExecutable</key><string>clipbridge</string>
  <key>CFBundleVersion</key><string>${PLIST_VERSION}</string>
  <key>CFBundleShortVersionString</key><string>${PLIST_VERSION}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleIconFile</key><string>icon</string>
  <key>LSMinimumSystemVersion</key><string>${MACOS_MIN_VERSION}</string>
  <!-- 菜单栏常驻、无 Dock 图标 -->
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

# 临时 ad-hoc 签名，便于本机授予通知权限（无开发者证书时使用 - 签名）。
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || echo "（codesign 跳过，未签名也可本机测试）"

echo "==> 完成：$APP"
echo "启动：open $APP   （首次会请求通知权限）"
