// Package autostart 负责桌面客户端的「开机自启」开关。各平台的具体机制见
// autostart_windows.go（注册表 Run 键）、autostart_darwin.go（SMAppService 登录项，裸二进制回退 LaunchAgent）
// 与 autostart_other.go（不支持的平台）；本文件放跨平台共用的写入校验。
package autostart

import (
	"errors"
	"fmt"
)

// verify 在写入/删除之后回读一次实际状态，确认设置真的落地了。
//
// 权限受限的环境（组策略限制、安全软件拦截、被重定向或只读的配置目录）经常让写入
// 调用返回「成功」，结果却被静默丢弃。没有这一步，界面上的开关就会表现为
// 「点了没反应、既不报错也不生效」，用户无从判断。
func verify(want bool) error {
	got, err := Enabled()
	if err != nil {
		return fmt.Errorf("校验开机自启状态失败：%w", err)
	}
	if got == want {
		return nil
	}
	if want {
		return errors.New("开机自启未能写入，可能被系统策略或安全软件阻止")
	}
	return errors.New("开机自启未能移除，可能被系统策略或安全软件阻止")
}
