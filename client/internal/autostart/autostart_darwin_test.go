//go:build darwin

package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSetEnabledRoundTrip 覆盖启用 → 停用的正常往返：plist 写在用户目录下，
// 内容指向当前可执行文件，停用后文件消失且重复停用不报错。
func TestSetEnabledRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if on, err := Enabled(); err != nil || on {
		t.Fatalf("初始状态应为未启用：on=%v err=%v", on, err)
	}
	if err := Set(true); err != nil {
		t.Fatalf("启用失败：%v", err)
	}
	on, err := Enabled()
	if err != nil || !on {
		t.Fatalf("启用后应为已启用：on=%v err=%v", on, err)
	}
	b, err := os.ReadFile(filepath.Join(home, "Library", "LaunchAgents", label+".plist"))
	if err != nil {
		t.Fatalf("读取 plist 失败：%v", err)
	}
	exe, _ := os.Executable()
	if !strings.Contains(string(b), exe) || !strings.Contains(string(b), label) {
		t.Fatalf("plist 内容缺少可执行文件路径或 Label：%s", b)
	}

	if err := Set(false); err != nil {
		t.Fatalf("停用失败：%v", err)
	}
	if on, err := Enabled(); err != nil || on {
		t.Fatalf("停用后应为未启用：on=%v err=%v", on, err)
	}
	if err := Set(false); err != nil {
		t.Fatalf("重复停用不应报错：%v", err)
	}
}

// TestSetReportsWriteFailure 是本次修复的核心：目录不可写时必须报错，
// 而不是静默地「什么都没发生」。
func TestSetReportsWriteFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root 会绕过目录权限，跳过")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("准备目录失败：%v", err)
	}
	if err := os.Chmod(dir, 0o500); err != nil { // 只读：可进入、不可写
		t.Fatalf("改权限失败：%v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	if err := Set(true); err == nil {
		t.Fatal("目录不可写时启用应报错，却返回了 nil")
	}
}
