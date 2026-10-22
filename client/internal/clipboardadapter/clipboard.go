// Package clipboardadapter implements engine.Clipboard against the real system
// clipboard. Text and PNG images use golang.design/x/clipboard (cross-platform);
// rich text (RTF/HTML) and file references use the native macOS NSPasteboard via
// cgo (see clipboard_darwin.go). A single WatchClipboard channel reports typed
// changes; non-darwin builds (clipboard_other.go) report only text and images.
package clipboardadapter

import (
	"context"

	"golang.design/x/clipboard"
)

// ClipKind is the type of content a clipboard change carries.
type ClipKind int

const (
	KindNone ClipKind = iota
	KindText
	KindImage
	KindRichText
	KindFile
)

// ClipEvent is one typed clipboard change emitted by WatchClipboard. Only the
// fields relevant to Kind are populated.
type ClipEvent struct {
	Kind       ClipKind
	Text       string // KindText
	Image      []byte // KindImage (PNG)
	Rich       []byte // KindRichText (RTF or HTML bytes)
	RichFormat string // KindRichText: "rtf" | "html"
	Plain      string // KindRichText: plain-text fallback
	FilePath   string // KindFile: absolute path
}

// System is the OS-backed clipboard adapter.
type System struct{}

// New initializes the platform clipboard, returning an error if unavailable
// (the caller surfaces this as a persistent warning but keeps running).
func New() (*System, error) {
	if err := clipboard.Init(); err != nil {
		return nil, err
	}
	return &System{}, nil
}

// ReadText returns the current clipboard text and whether any text is present.
// 读取失败（含剪贴板里没有文本时的 ErrNoData）一律视为「无文本」。
func (s *System) ReadText() (string, bool) {
	b, err := clipboard.Read(context.Background(), clipboard.FmtText)
	if err != nil || len(b) == 0 {
		return "", false
	}
	return string(b), true
}

// WriteText replaces the clipboard text. 数据在 Write 返回时已落到剪贴板；返回的
// channel 只在之后被别人覆盖时触发，无需等待。
func (s *System) WriteText(text string) error {
	_, err := clipboard.Write(context.Background(), clipboard.FmtText, []byte(text))
	return err
}

// ReadImage returns the current clipboard PNG image bytes, if any.
func (s *System) ReadImage() ([]byte, bool) {
	b, err := clipboard.Read(context.Background(), clipboard.FmtImage)
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return b, true
}

// WriteImage places PNG image bytes on the clipboard.
func (s *System) WriteImage(png []byte) error {
	_, err := clipboard.Write(context.Background(), clipboard.FmtImage, png)
	return err
}
