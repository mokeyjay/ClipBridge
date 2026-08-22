//go:build darwin

// macOS 下的开机自启：在用户目录写一份 LaunchAgent plist，指向当前可执行文件。
// 全部落在 ~/Library 内，普通用户权限即可；写不进去时一律报错，不静默吞掉。
package autostart

import (
	"fmt"
	"os"
	"path/filepath"
)

// label is the LaunchAgent identifier (and plist file base name).
const label = "com.clipbridge.desktop"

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

// plistPath returns the LaunchAgent file path under the user's home.
func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("定位用户目录失败：%w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

// Enabled 报告 LaunchAgent plist 是否存在。除「文件不存在」外的错误（例如目录
// 无读取权限）如实返回，不当作「未启用」。
func Enabled() (bool, error) {
	p, err := plistPath()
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

// Set 写入或删除 LaunchAgent plist，随后回读校验，确保设置确实生效。
func Set(enable bool) error {
	p, err := plistPath()
	if err != nil {
		return err
	}
	if !enable {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("删除自启配置 %s 失败：%w", p, err)
		}
		return verify(false)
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
