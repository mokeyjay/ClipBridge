//go:build darwin

// macOS 下的开机自启：
//   - 在 .app 包内运行（正式安装）时使用 SMAppService 登录项（见 smappservice_darwin.go），
//     以应用自身身份注册，不受 ad-hoc 签名每次构建身份变化影响；
//   - 直接运行裸二进制（开发调试、单元测试）时回退为用户级 LaunchAgent plist。
//
// 两种方式写不进去时一律报错，不静默吞掉。
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// label is the LaunchAgent identifier (and plist file base name).
const label = "moe.mok.clipbridge"

// legacyLabels 是旧版本写过的 LaunchAgent 标识；改用 SMAppService 后需清理，避免登录时重复启动。
var legacyLabels = []string{label, "com.clipbridge.desktop"}

// plistTemplate launches the current executable at login.
const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`

// useSMAppService 判断是否走 SMAppService：须在 .app 包内运行且系统支持。
func useSMAppService() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return strings.Contains(exe, ".app/Contents/MacOS/") && smStatus() != smUnavailable
}

// plistPathFor returns the LaunchAgent file path for the given label under the user's home.
func plistPathFor(l string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("定位用户目录失败：%w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", l+".plist"), nil
}

// launchAgentEnabled 报告当前 label 的 LaunchAgent plist 是否存在。除「文件不存在」外的
// 错误（例如目录无读取权限）如实返回，不当作「未启用」。
func launchAgentEnabled() (bool, error) {
	p, err := plistPathFor(label)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(p); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("读取自启配置 %s 失败：%w", p, err)
	}
	return true, nil
}

// removeLaunchAgents 删除给定标识的 LaunchAgent plist，文件不存在不算错误。
func removeLaunchAgents(labels ...string) error {
	for _, l := range labels {
		p, err := plistPathFor(l)
		if err != nil {
			return err
		}
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("删除自启配置 %s 失败：%w", p, err)
		}
	}
	return nil
}

// Enabled 报告开机自启是否实际生效。SMAppService 处于「需要批准」（用户在系统设置里
// 关掉了）时登录不会启动，按未启用处理。
func Enabled() (bool, error) {
	if useSMAppService() {
		return smStatus() == smEnabled, nil
	}
	return launchAgentEnabled()
}

// Set 启用或停用开机自启，随后回读校验，确保设置确实生效。
func Set(enable bool) error {
	if useSMAppService() {
		return setSMAppService(enable)
	}
	return setLaunchAgent(enable)
}

// setSMAppService 用 SMAppService 注册/注销登录项，并清理旧版本留下的 LaunchAgent。
func setSMAppService(enable bool) error {
	// 步骤 1：无论开关方向，都先清掉旧 LaunchAgent（迁移 + 防重复启动）
	if err := removeLaunchAgents(legacyLabels...); err != nil {
		return err
	}
	// 步骤 2：注册或注销
	if err := smSet(enable); err != nil {
		if enable {
			return fmt.Errorf("注册登录项失败：%w", err)
		}
		return fmt.Errorf("移除登录项失败：%w", err)
	}
	// 步骤 3：用户曾在系统设置里关掉过本应用的登录项时，注册后仍需其手动批准
	if enable && smStatus() == smRequiresApproval {
		smOpenSettings()
		return errors.New("需要在「系统设置 → 通用 → 登录项与扩展」中允许剪驿，已为你打开该页面")
	}
	return verify(enable)
}

// setLaunchAgent 写入或删除 LaunchAgent plist（裸二进制运行时的回退方案）。
func setLaunchAgent(enable bool) error {
	if !enable {
		if err := removeLaunchAgents(label); err != nil {
			return err
		}
		return verify(false)
	}
	p, err := plistPathFor(label)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取程序路径失败：%w", err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("创建目录 %s 失败：%w", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, []byte(fmt.Sprintf(plistTemplate, label, exe)), 0o644); err != nil {
		return fmt.Errorf("写入自启配置 %s 失败：%w", p, err)
	}
	return verify(true)
}
