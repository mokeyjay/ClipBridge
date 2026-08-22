//go:build windows

// Windows 下的开机自启：写用户级（HKCU）的 Run 键，指向当前可执行文件。
// 不涉及 HKLM，因此普通用户权限即可；写不进去时一律报错，不静默吞掉。
package autostart

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

// appValue 是 Run 键下本程序的值名。
const appValue = "ClipBridge"

// runKey 是当前用户的自启注册表路径。
const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// approvedKey 是「启动应用」开关（任务管理器→启动 / 设置→应用→启动）的状态位置。
// Run 键里有值、但这里被标记为禁用时，登录时依然不会启动本程序——这正是
// 「注册表看着写成功了却始终不自启」的常见原因。
const approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

// Enabled 报告开机自启当前是否真正生效：Run 键里有本程序的值，且没有被
// 「启动应用」开关禁用。注册表读不出来时返回错误，而不是当作「未启用」。
func Enabled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil // Run 键不存在 = 未启用
		}
		return false, fmt.Errorf("打开注册表 %s 失败：%w", runKey, err)
	}
	defer k.Close()
	if _, _, err := k.GetStringValue(appValue); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("读取注册表值 %s 失败：%w", appValue, err)
	}
	return approvedEnabled()
}

// Set 按需写入或删除 Run 键的值，随后回读校验，确保设置确实生效。
func Set(enable bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表 %s 失败（可能被系统策略限制）：%w", runKey, err)
	}
	defer k.Close()
	if enable {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("获取程序路径失败：%w", err)
		}
		if err := k.SetStringValue(appValue, exe); err != nil {
			return fmt.Errorf("写入注册表值 %s 失败（可能被系统策略或安全软件拦截）：%w", appValue, err)
		}
		// Run 键写好后还要解除「启动应用」里可能存在的禁用标记，否则不会真的自启。
		if err := clearApproval(); err != nil {
			return err
		}
	} else if err := k.DeleteValue(appValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("删除注册表值 %s 失败：%w", appValue, err)
	}
	return verify(enable)
}

// approvedEnabled 报告「启动应用」开关是否允许本程序自启；没有相关记录时视为允许。
func approvedEnabled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return true, nil
		}
		return false, fmt.Errorf("打开注册表 %s 失败：%w", approvedKey, err)
	}
	defer k.Close()
	v, _, err := k.GetBinaryValue(appValue)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return true, nil
		}
		return false, fmt.Errorf("读取启动项开关状态失败：%w", err)
	}
	// 首字节最低位为 1 表示已被用户或策略禁用（常见取值：02 = 启用、03 = 禁用）。
	return len(v) == 0 || v[0]&1 == 0, nil
}

// clearApproval 移除「启动应用」里的禁用标记，让 Run 键恢复生效；无记录时直接返回。
func clearApproval() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("打开注册表 %s 失败：%w", approvedKey, err)
	}
	defer k.Close()
	if err := k.DeleteValue(appValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("本程序已被「启动应用」禁用且无法解除，请在任务管理器→启动应用中手动启用：%w", err)
	}
	return nil
}
