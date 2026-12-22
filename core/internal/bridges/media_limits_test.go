package bridges

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"maunium.net/go/mautrix/bridgev2"

	"github.com/IAMichan/atrium/core/internal/media"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	md, err := media.New(filepath.Join(t.TempDir(), "media"))
	if err != nil {
		t.Fatal(err)
	}
	return &Manager{log: zerolog.Nop(), media: md}
}

func writes(n int, called *bool) bridgev2.FileStreamCallback {
	return func(w io.Writer) (*bridgev2.FileStreamResult, error) {
		*called = true
		_, err := w.Write(make([]byte, n))
		return &bridgev2.FileStreamResult{MimeType: "video/mp4", FileName: "clip.mp4"}, err
	}
}

func TestADownloadThatGrowsPastTheCapStopsAndLeavesNoFile(t *testing.T) {
	m := testManager(t)
	m.media.SetLimits(10, 1)
	var called bool
	_, _, _, err := m.ingest(-1, writes(20, &called))
	if !errors.Is(err, media.ErrTooLarge) {
		t.Fatalf("20 bytes with a cap of 10: %v", err)
	}
	if left, _ := os.ReadDir(filepath.Join(filepath.Dir(m.media.Dir()), "media", "tmp")); len(left) != 0 {
		t.Errorf("%d temporary files left", len(left))
	}
	// A size the network reports is judged before the download starts.
	called = false
	if _, _, _, err = m.ingest(1<<30, writes(1, &called)); !errors.Is(err, media.ErrTooLarge) || called {
		t.Errorf("reported size over the cap: err %v, download started %v", err, called)
	}
}

// The connectors do file.(*os.File) without a check, and some read back what they wrote.
func TestTheDownloadCallbackGetsARealFile(t *testing.T) {
	m := testManager(t)
	m.media.SetLimits(0, 1)
	mid, n, _, err := m.ingest(-1, func(w io.Writer) (*bridgev2.FileStreamResult, error) {
		f, ok := w.(*os.File)
		if !ok {
			t.Fatalf("the callback got a %T; the connectors need an *os.File", w)
		}
		if _, err := f.WriteString("hello"); err != nil {
			return nil, err
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		back, err := io.ReadAll(f)
		if string(back) != "hello" {
			t.Errorf("read back %q", back)
		}
		return &bridgev2.FileStreamResult{MimeType: "text/plain", FileName: "a.txt"}, err
	})
	if err != nil || mid == "" || n != 5 {
		t.Fatalf("stored %q, %d bytes: %v", mid, n, err)
	}
}

// A download without an announced size and without an end is stopped while it runs.
func TestAnEndlessDownloadIsStopped(t *testing.T) {
	old := guardEvery
	guardEvery = 5 * time.Millisecond
	t.Cleanup(func() { guardEvery = old })
	m := testManager(t)
	m.media.SetLimits(1<<20, 1)
	deadline := time.Now().Add(20 * time.Second)
	_, _, _, err := m.ingest(-1, func(w io.Writer) (*bridgev2.FileStreamResult, error) {
		for time.Now().Before(deadline) {
			if _, err := w.Write(make([]byte, 4096)); err != nil {
				return nil, err
			}
		}
		t.Error("the download was never stopped")
		return nil, errors.New("not stopped")
	})
	if !errors.Is(err, media.ErrTooLarge) {
		t.Fatalf("an endless download: %v", err)
	}
	if left, _ := os.ReadDir(filepath.Join(m.media.Dir(), "tmp")); len(left) != 0 {
		t.Errorf("%d temporary files left", len(left))
	}
}

func TestAFileRefusedForLackOfDiskSpaceBecomesAStateWithARetry(t *testing.T) {
	m := testManager(t)
	m.media.SetLimits(0, 1<<62)
	var called bool
	cb := writes(5, &called)
	_, _, _, err := m.ingest(5, cb)
	var r *media.Refusal
	if !errors.As(err, &r) || r.Reason != media.ReasonLowDisk || called {
		t.Fatalf("low disk: %v, download started %v", err, called)
	}
	uri := m.refuse(r, 5, cb)
	reason, token, ok := parseRefused(mediaIDFromURI(uri))
	if !ok || reason != media.ReasonLowDisk || token == "" {
		t.Fatalf("placeholder %q parsed as %q %q %v", uri, reason, token, ok)
	}
	a := refusedAttachment(reason, token, "video", "clip.mp4", nil)
	if a.State != media.ReasonLowDisk || a.RetryRef != token || a.ID != "" {
		t.Errorf("attachment %+v", a)
	}
	// Space is made; the retry fetches it again with the saved download.
	m.media.SetLimits(0, 1)
	p, ok := m.retries.get(token)
	if !ok {
		t.Fatal("the means to retry were not kept")
	}
	mid, n, res, err := m.ingest(p.size, p.cb)
	if err != nil || mid == "" || n != 5 || res.FileName != "clip.mp4" {
		t.Fatalf("retry: %q %d %v", mid, n, err)
	}
	// A retry that is unknown (after a restart) says so.
	if _, err = m.RetryMedia(context.Background(), "m1", "nothing"); !errors.Is(err, media.ErrGone) {
		t.Errorf("unknown retry: %v", err)
	}
}

func TestATooLargeFileHasAStateButNoRetry(t *testing.T) {
	m := testManager(t)
	m.media.SetLimits(10, 1)
	uri := m.refuse(&media.Refusal{Reason: media.ReasonTooLarge, Size: 99, Limit: 10}, 99, writes(99, new(bool)))
	reason, token, ok := parseRefused(mediaIDFromURI(uri))
	if !ok || reason != media.ReasonTooLarge || token != "" {
		t.Errorf("parsed as %q %q %v", reason, token, ok)
	}
	if len(m.retries.items) != 0 {
		t.Error("a file that is too large was kept for a retry that could never work")
	}
}

func TestRetriesAreBounded(t *testing.T) {
	var r mediaRetries
	first := r.add(&pendingMedia{})
	for i := 0; i < maxRetries+5; i++ {
		r.add(&pendingMedia{})
	}
	if _, ok := r.get(first); ok {
		t.Error("the oldest retry was kept past the limit")
	}
	if len(r.items) != maxRetries {
		t.Errorf("%d retries kept, want %d", len(r.items), maxRetries)
	}
}

func TestAnOrdinaryMediaIDIsNotAPlaceholder(t *testing.T) {
	if _, _, ok := parseRefused("0123456789abcdef"); ok {
		t.Error("an ordinary id was read as a placeholder")
	}
}
