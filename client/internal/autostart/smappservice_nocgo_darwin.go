//go:build darwin && !cgo

// 关闭 cgo 编译时无法调用 SMAppService：视为不可用，自启回退为 LaunchAgent。
package autostart

import "errors"

// smState 是主应用登录项的状态。
type smState int

const (
	smUnavailable smState = iota
	smNotRegistered
	smEnabled
	smRequiresApproval
)

// smStatus 在无 cgo 构建下恒为不可用。
func smStatus() smState { return smUnavailable }

// smSet 在无 cgo 构建下不可用（useSMAppService 为 false，实际不会被调用）。
func smSet(bool) error { return errors.New("当前构建未启用 cgo，无法使用 SMAppService") }

// smOpenSettings 在无 cgo 构建下为空操作。
func smOpenSettings() {}
