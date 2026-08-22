package guiservice

import (
	"os"
	"path/filepath"
	"testing"
)

// newTestApp 构造一个没有凭据目录/剪贴板的 App：足够覆盖纯校验类的绑定方法。
func newTestApp() *App { return NewApp("test", nil, "", nil, nil, nil) }

// TestSetDirectionRejectsUnknown：非法同步方向必须报错，而不是被塞进引擎导致行为诡异。
func TestSetDirectionRejectsUnknown(t *testing.T) {
	a := newTestApp()
	if err := a.SetDirection("sideways"); err == nil {
		t.Fatal("未知同步方向应报错")
	}
	for _, d := range []string{"bidirectional", "upload_only", "download_only"} {
		if err := a.SetDirection(d); err != nil {
			t.Fatalf("合法方向 %s 不应报错：%v", d, err)
		}
	}
}

// TestSetNotifyPolicyRejectsUnknown：同上，通知策略也要校验。
func TestSetNotifyPolicyRejectsUnknown(t *testing.T) {
	a := newTestApp()
	if err := a.SetNotifyPolicy("loud"); err == nil {
		t.Fatal("未知通知策略应报错")
	}
	for _, p := range []string{"quiet", "default", "verbose"} {
		if err := a.SetNotifyPolicy(p); err != nil {
			t.Fatalf("合法策略 %s 不应报错：%v", p, err)
		}
	}
}

// TestSetPausedWithoutStore：凭据目录尚未就绪时切换暂停不应报错（内存状态已生效，
// 无处可存也无需惊动用户）。
func TestSetPausedWithoutStore(t *testing.T) {
	a := newTestApp()
	if err := a.SetPaused(true); err != nil {
		t.Fatalf("未就绪时暂停不应报错：%v", err)
	}
	if !a.Status().Paused {
		t.Fatal("暂停状态未生效")
	}
}

// TestCheckWritableDir：目录能建能写才算通过；只读目录必须报错，否则一个用不了的
// 接收目录会被存进配置，直到几天后收到文件时才炸。
func TestCheckWritableDir(t *testing.T) {
	base := t.TempDir()
	ok := filepath.Join(base, "recv")
	if err := checkWritableDir(ok); err != nil {
		t.Fatalf("可写目录不应报错：%v", err)
	}
	if _, err := os.Stat(ok); err != nil {
		t.Fatalf("目录应已创建：%v", err)
	}
	if entries, _ := os.ReadDir(ok); len(entries) != 0 {
		t.Fatalf("探针文件应被清理，实际残留 %d 个", len(entries))
	}

	if os.Geteuid() == 0 {
		t.Skip("root 会绕过目录权限，跳过只读用例")
	}
	ro := filepath.Join(base, "readonly")
	if err := os.MkdirAll(ro, 0o500); err != nil {
		t.Fatalf("准备只读目录失败：%v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })
	if err := checkWritableDir(ro); err == nil {
		t.Fatal("只读目录应报错")
	}
}
