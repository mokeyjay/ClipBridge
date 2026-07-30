//go:build !darwin && !windows

package clipboardadapter

import (
	"context"

	"golang.design/x/clipboard"
)

// WatchClipboard emits text and image change events via golang.design. Rich text
// (RTF/HTML) and file URLs are unsupported here, so other platforms report only
// Text and Image kinds. Ends when ctx is cancelled or the source channel closes.
func (s *System) WatchClipboard(ctx context.Context) <-chan ClipEvent {
	out := make(chan ClipEvent, 1)
	changes := clipboard.Watch(ctx, clipboard.FmtText, clipboard.FmtImage)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case change, ok := <-changes:
				if !ok {
					return
				}
				switch change.Format {
				case clipboard.FmtText:
					emit(ctx, out, ClipEvent{Kind: KindText, Text: string(change.Bytes)})
				case clipboard.FmtImage:
					emit(ctx, out, ClipEvent{Kind: KindImage, Image: change.Bytes})
				}
			}
		}
	}()
	return out
}

// emit sends an event unless ctx is cancelled first.
func emit(ctx context.Context, out chan<- ClipEvent, ev ClipEvent) {
	select {
	case out <- ev:
	case <-ctx.Done():
	}
}

// WriteRichText is a no-op off macOS (rich clipboard types are macOS-only).
func (s *System) WriteRichText(format string, rich []byte, plain string) error { return nil }

// WriteFile is a no-op off macOS (file-URL clipboard write-back is macOS-only).
func (s *System) WriteFile(path string) error { return nil }
