package sync_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/IAMichan/atrium/core/internal/store"
)

// TestLiveServer checks a server that is already running, for example after a
// deploy. It is skipped unless ATRIUM_LIVE_URL is set:
//
//	ATRIUM_LIVE_URL=https://sync.example.org ATRIUM_LIVE_INVITE=... \
//	  go test ./internal/sync -run TestLiveServer -v
//
// It makes one throwaway account, syncs two computers and deletes the account.
// With ATRIUM_LIVE_RESTART=<file> it stops halfway until that file exists, so you
// can restart the server and see that nothing was lost.
func TestLiveServer(t *testing.T) {
	url := os.Getenv("ATRIUM_LIVE_URL")
	if url == "" {
		t.Skip("ATRIUM_LIVE_URL is not set")
	}
	ctx := context.Background()
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	name, pass := "check-"+hex.EncodeToString(raw[:4]), hex.EncodeToString(raw)
	a, b, c := newDevice(t, "alpha", "bob"), newDevice(t, "beta", "bob"), newDevice(t, "gamma", "bob")

	if _, err := a.eng.SignUp(ctx, url, name, pass, "not-the-code", a.name); err == nil {
		t.Error("a wrong invite code must not open an account")
	}
	if _, err := a.eng.SignUp(ctx, url, name, pass, os.Getenv("ATRIUM_LIVE_INVITE"), a.name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if a.eng.Status(ctx).SignedIn {
			_ = a.eng.DeleteAccount(ctx)
		}
	})
	a.patch("bob", store.ChatPatch{Pinned: ptr(true), CustomTitle: ptr("Bobby")})
	a.sync()
	if err := b.eng.SignIn(ctx, url, name, pass, b.name); err != nil {
		t.Fatal(err)
	}
	settle(a, b)
	if got := b.chat("bob"); !got.Pinned || got.CustomTitle != "Bobby" {
		t.Fatalf("beta did not get alpha's changes: %+v", got)
	}
	t.Log("two computers agree")

	if gate := os.Getenv("ATRIUM_LIVE_RESTART"); gate != "" {
		t.Log("restart the server, then create", gate)
		for deadline := time.Now().Add(9 * time.Minute); ; time.Sleep(time.Second) {
			if _, err := os.Stat(gate); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("no restart within nine minutes")
			}
		}
	}

	b.patch("bob", store.ChatPatch{Archived: ptr(true)})
	settle(b, a)
	if !a.chat("bob").Archived {
		t.Fatal("alpha did not get beta's change")
	}
	if err := c.eng.SignIn(ctx, url, name, pass, c.name); err != nil {
		t.Fatal(err)
	}
	settle(c)
	if got := c.chat("bob"); !got.Pinned || !got.Archived || got.CustomTitle != "Bobby" {
		t.Fatalf("a new computer did not get everything: %+v", got)
	}
	t.Log("a third computer has everything")

	if err := a.eng.DeleteAccount(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.eng.SignIn(ctx, url, name, pass, b.name); err == nil {
		t.Fatal("the account must be gone")
	}

	res, err := http.Get(url + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body := make([]byte, 512)
	n, _ := res.Body.Read(body)
	if string(body[:n]) != "ok" && string(body[:n]) != "ok\n" {
		t.Errorf("health check says %q", body[:n])
	}
}
