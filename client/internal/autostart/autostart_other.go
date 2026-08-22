//go:build !windows && !darwin

// 没有对应机制的平台：开机自启不可用。Set 明确报错而不是假装成功，
// 免得界面上的开关点了「没反应也不报错」。
package autostart

import "errors"

// Enabled 在不支持的平台上恒为未启用。
func Enabled() (bool, error) { return false, nil }

// Set 在不支持的平台上直接报错。
func Set(enable bool) error { return errors.New("当前平台不支持开机自启") }
