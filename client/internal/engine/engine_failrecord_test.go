package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/mokeyjay/clipbridge/client/internal/e2ee"
	"github.com/mokeyjay/clipbridge/shared/protocol"
)

// failingClipboard 是一块写入永远失败的剪贴板（被别的进程独占、平台不支持该类型）。
type failingClipboard struct{ fakeClipboard }

func (c *failingClipboard) WriteText(string) error  { return errors.New("clipboard busy") }
func (c *failingClipboard) WriteImage([]byte) error { return errors.New("clipboard busy") }
func (c *failingClipboard) WriteRichText(string, []byte, string) error {
	return errors.New("clipboard busy")
}

// seedTextDelivery 在 fake server 上放一条投给本机的文本投递。
func seedTextDelivery(t *testing.T, f *fakeServer, myPub []byte, msg string) {
	t.Helper()
	dek, _ := e2ee.NewDEK()
	hdr := e2ee.Header{ProtocolVersion: protocol.ProtocolVersion, ItemID: "item-1", SourceDeviceID: "remote", ContentType: protocol.ContentText}
	var ct bytes.Buffer
	res, _ := e2ee.EncryptStream(&ct, bytes.NewReader([]byte(msg)), dek, hdr, e2ee.DefaultChunkSize)
	wrapped, _ := e2ee.WrapDEK(myPub, dek, hdr, "me")
	f.pending = []protocol.DeliveryManifest{{
		DeliveryID: "del-1", ItemID: "item-1", SourceDeviceID: "remote", ContentType: protocol.ContentText,
		CiphertextSizeBytes: res.CiphertextSizeBytes, CiphertextSHA256: res.CiphertextSHA256,
		ChunkSizeBytes: res.ChunkSizeBytes, TotalChunks: res.TotalChunks,
		WrappedDEK: base64.StdEncoding.EncodeToString(wrapped),
	}}
	f.contents["del-1"] = ct.Bytes()
}

// lastEvent 返回同步记录的最后一条。
func lastEvent(t *testing.T, eng *Engine) Event {
	t.Helper()
	h := eng.History()
	if len(h) == 0 {
		t.Fatal("同步记录为空，失败没有被记录下来")
	}
	return h[len(h)-1]
}

// TestClipWriteFailureIsRecorded：内容解密成功、写剪贴板失败时必须留下失败记录。
// 这条投递已被 reject、服务端不再保留，用户等于什么都没拿到——界面上不能一片安静。
func TestClipWriteFailureIsRecorded(t *testing.T) {
	f := newFakeServer(t)
	myPriv, myPub, _ := e2ee.GenerateDeviceKey()
	eng := New(Identity{DeviceID: "me", UserID: "u", PrivateKey: myPriv}, f.client("tok"), &failingClipboard{})
	seedTextDelivery(t, f, myPub, "hello")

	if err := eng.SyncPending(context.Background()); err == nil {
		t.Fatal("写剪贴板失败时 SyncPending 应返回错误")
	}
	ev := lastEvent(t, eng)
	if ev.Status != StatusFailed || ev.Detail != DetailClipWriteFailed {
		t.Fatalf("记录 = %s/%s，期望 %s/%s", ev.Status, ev.Detail, StatusFailed, DetailClipWriteFailed)
	}
}

// TestDownloadFailureIsRecorded：密文取不回来时也要留下失败记录。
func TestDownloadFailureIsRecorded(t *testing.T) {
	f := newFakeServer(t)
	myPriv, myPub, _ := e2ee.GenerateDeviceKey()
	eng := New(Identity{DeviceID: "me", UserID: "u", PrivateKey: myPriv}, f.client("tok"), &fakeClipboard{})
	seedTextDelivery(t, f, myPub, "hello")
	delete(f.contents, "del-1") // 服务端取不到密文体

	if err := eng.SyncPending(context.Background()); err == nil {
		t.Fatal("下载失败时 SyncPending 应返回错误")
	}
	ev := lastEvent(t, eng)
	if ev.Status != StatusFailed || ev.Detail != DetailDownloadFailed {
		t.Fatalf("记录 = %s/%s，期望 %s/%s", ev.Status, ev.Detail, StatusFailed, DetailDownloadFailed)
	}
}

// TestUnusableTargetKeyIsRecordedAsFailure：目标公钥损坏时报「公钥无法使用」而不是
// 含混的「无可信在线目标」——后者会让用户以为对端没开机，白白排查半天。
func TestUnusableTargetKeyIsRecordedAsFailure(t *testing.T) {
	f := newFakeServer(t)
	f.targets = []protocol.TargetDevice{{DeviceID: "target", HPKEPublicKey: "!!!not-base64!!!"}}
	priv, _, _ := e2ee.GenerateDeviceKey()
	eng := New(Identity{DeviceID: "me", UserID: "u", PrivateKey: priv}, f.client("tok"), &fakeClipboard{})

	if err := eng.PublishText(context.Background(), "hi"); err != nil {
		t.Fatalf("publish: %v", err)
	}
	ev := lastEvent(t, eng)
	if ev.Status != StatusFailed || ev.Detail != DetailNoUsableTarget {
		t.Fatalf("记录 = %s/%s，期望 %s/%s", ev.Status, ev.Detail, StatusFailed, DetailNoUsableTarget)
	}
}
