package crypt

import (
	"bytes"
	"errors"
	"github.com/IAMichan/atrium/core/internal/sync/proto"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPasswordKeysAreSplitAndStable(t *testing.T) {
	salt := NewSalt()
	k := TestKDF()
	a := FromPassword("correct horse battery", salt, k)
	b := FromPassword("correct horse battery", salt, k)
	if !bytes.Equal(a.Auth, b.Auth) || !bytes.Equal(a.Wrap, b.Wrap) {
		t.Fatal("same password and salt must give the same keys")
	}
	if bytes.Equal(a.Auth, a.Wrap) {
		t.Fatal("auth and wrap keys must differ")
	}
	c := FromPassword("another password", salt, k)
	if bytes.Equal(a.Auth, c.Auth) {
		t.Fatal("different password, same auth key")
	}
	d := FromPassword("correct horse battery", NewSalt(), k)
	if bytes.Equal(a.Auth, d.Auth) {
		t.Fatal("different salt, same auth key")
	}
}

func TestDataKeyWrapRoundTripAndWrongPassword(t *testing.T) {
	salt, k := NewSalt(), TestKDF()
	dk := NewDataKey()
	cred := FromPassword("hunter2 hunter2", salt, k)
	blob := WrapKey(cred.Wrap, dk, "Me")
	got, err := UnwrapKey(cred.Wrap, blob, "me")
	if err != nil || !bytes.Equal(got, dk) {
		t.Fatalf("round trip: %v", err)
	}
	wrong := FromPassword("hunter3 hunter3", salt, k)
	if _, err := UnwrapKey(wrong.Wrap, blob, "me"); err == nil {
		t.Fatal("wrong password must not unwrap")
	}
	if _, err := UnwrapKey(cred.Wrap, blob, "someone-else"); err == nil {
		t.Fatal("a wrapped key must be bound to the account")
	}
	blob[len(blob)-1] ^= 1
	if _, err := UnwrapKey(cred.Wrap, blob, "me"); err == nil {
		t.Fatal("tampering must be detected")
	}
}

func TestKeyCheck(t *testing.T) {
	dk := NewDataKey()
	if !VerifyKeyCheck(dk, KeyCheck(dk)) {
		t.Fatal("own key check must verify")
	}
	if VerifyKeyCheck(NewDataKey(), KeyCheck(dk)) {
		t.Fatal("another key must not verify")
	}
}

func TestRecordRoundTripTamperAndReplay(t *testing.T) {
	dk := NewDataKey()
	rid := RecordID(dk, "chat", "wa|1|dm:2")
	if rid != RecordID(dk, "chat", "wa|1|dm:2") {
		t.Fatal("record ids must be stable")
	}
	if rid == RecordID(dk, "chat", "wa|1|dm:3") || rid == RecordID(NewDataKey(), "chat", "wa|1|dm:2") {
		t.Fatal("record ids must differ per key and per item")
	}
	if strings.Contains(rid, "chat") {
		t.Fatal("record id must not leak the type")
	}
	plain := []byte(`{"a":1}`)
	blob := SealRecord(dk, "acct", rid, plain)
	if bytes.Contains(blob, plain) {
		t.Fatal("blob contains plain text")
	}
	if len(blob)%256 > 64 && len(SealRecord(dk, "acct", rid, []byte("x"))) != len(SealRecord(dk, "acct", rid, []byte("yy"))) {
		t.Fatal("short records must be padded to the same size")
	}
	got, err := OpenRecord(dk, "acct", rid, blob)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("round trip: %v %q", err, got)
	}
	// Same ciphertext twice must never repeat (random nonce).
	if bytes.Equal(blob, SealRecord(dk, "acct", rid, plain)) {
		t.Fatal("nonce reuse")
	}
	// Tampering anywhere.
	for _, i := range []int{0, 1, 5, len(blob) / 2, len(blob) - 1} {
		bad := append([]byte{}, blob...)
		bad[i] ^= 0x40
		if _, err := OpenRecord(dk, "acct", rid, bad); !errors.Is(err, ErrDecrypt) {
			t.Fatalf("byte %d: want ErrDecrypt, got %v", i, err)
		}
	}
	// Replay under another record id or another account (mixing).
	if _, err := OpenRecord(dk, "acct", RecordID(dk, "chat", "other"), blob); err == nil {
		t.Fatal("a blob must not open under another record id")
	}
	if _, err := OpenRecord(dk, "acct2", rid, blob); err == nil {
		t.Fatal("a blob must not open under another account")
	}
	if _, err := OpenRecord(NewDataKey(), "acct", rid, blob); err == nil {
		t.Fatal("wrong key")
	}
	if _, err := OpenRecord(dk, "acct", rid, blob[:10]); err == nil {
		t.Fatal("truncated blob")
	}
}

func TestRecoveryKey(t *testing.T) {
	k := NewRecoveryKey()
	s := k.Format()
	groups := strings.Split(s, "-")
	if len(groups) != 14 {
		t.Fatalf("want 14 groups, got %d (%s)", len(groups), s)
	}
	for _, g := range groups {
		if len(g) != 4 {
			t.Fatalf("group %q", g)
		}
	}
	if strings.ContainsAny(s, "01IO") {
		t.Fatalf("look-alike characters in %s", s)
	}
	for _, in := range []string{s, strings.ToLower(s), strings.ReplaceAll(s, "-", " ")} {
		back, err := ParseRecoveryKey(in)
		if err != nil || back != k {
			t.Fatalf("parse %q: %v", in, err)
		}
	}
	// Every single-character typo is caught.
	const alpha = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			continue
		}
		for _, c := range []byte{alpha[0], alpha[7], alpha[31]} {
			if c == s[i] {
				continue
			}
			bad := []byte(s)
			bad[i] = c
			if _, err := ParseRecoveryKey(string(bad)); !errors.Is(err, ErrChecksum) {
				t.Fatalf("typo at %d (%c) not caught", i, c)
			}
		}
	}
	if _, err := ParseRecoveryKey("short"); err == nil {
		t.Fatal("short input must fail")
	}
	// Wrapping with the recovery key and a second, new key.
	dk := NewDataKey()
	blob := k.Wrap(dk, "me")
	got, err := k.Unwrap(blob, "me")
	if err != nil || !bytes.Equal(got, dk) {
		t.Fatal("recovery unwrap")
	}
	if _, err := NewRecoveryKey().Unwrap(blob, "me"); err == nil {
		t.Fatal("an old or other key must not unwrap")
	}
	if bytes.Equal(k.Auth(), NewRecoveryKey().Auth()) {
		t.Fatal("auth must differ per key")
	}
}

func TestPairing(t *testing.T) {
	newDev, oldDev := NewPairKey(), NewPairKey()
	nonce := Random(16)
	commit := PairCommit(newDev.Public(), nonce)
	if !bytes.Equal(commit, PairCommit(newDev.Public(), nonce)) {
		t.Fatal("commitment must be deterministic")
	}
	if bytes.Equal(commit, PairCommit(oldDev.Public(), nonce)) {
		t.Fatal("commitment must bind the key")
	}
	sn, err := newDev.Session(oldDev.Public(), newDev.Public(), oldDev.Public(), nonce)
	if err != nil {
		t.Fatal(err)
	}
	so, err := oldDev.Session(newDev.Public(), newDev.Public(), oldDev.Public(), nonce)
	if err != nil {
		t.Fatal(err)
	}
	if sn.Code() != so.Code() || len(sn.Code()) != 7 {
		t.Fatalf("codes must match: %q %q", sn.Code(), so.Code())
	}
	dk := NewDataKey()
	got, err := sn.Open(so.Seal(dk))
	if err != nil || !bytes.Equal(got, dk) {
		t.Fatal("sealed key must open on the other side")
	}

	// A man in the middle who swaps keys gets different codes on each side.
	mitm := NewPairKey()
	sNew, _ := newDev.Session(mitm.Public(), newDev.Public(), mitm.Public(), nonce)
	sOld, _ := oldDev.Session(mitm.Public(), mitm.Public(), oldDev.Public(), nonce)
	if sNew.Code() == sOld.Code() {
		t.Fatal("a swapped key must show different codes")
	}
	if _, err := sNew.Open(sOld.Seal(dk)); err == nil {
		t.Fatal("a swapped key must not open the data key")
	}
}

// TestDefaultKDFCost derives a key once with the real parameters and reports
// the time and memory. It guards against a default that is too cheap or too heavy.
func TestDefaultKDFCost(t *testing.T) {
	kdf := DefaultKDF()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	_ = FromPassword("a reasonably long test password", NewSalt(), kdf)
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	alloc := (after.TotalAlloc - before.TotalAlloc) >> 20
	t.Logf("default KDF %+v: %v, about %d MiB allocated, %d cores", kdf, took, alloc, runtime.NumCPU())
	if took < 30*time.Millisecond {
		t.Errorf("the default key derivation takes %v: too cheap to slow down guessing", took)
	}
	if took > 10*time.Second {
		t.Errorf("the default key derivation takes %v: too slow for a sign-in", took)
	}
}

// Regression for the review (the proof of concept ground a nonce in 7 s): the
// approving device pins the new device's commitment when it offers its key, and
// a key and nonce the server picks afterwards cannot open that commitment.
func TestPairingCommitmentIsPinnedBeforeTheOldKeyIsKnown(t *testing.T) {
	// The honest new device commits first.
	newDev := NewPairKey()
	nonceN := Random(16)
	commit := PairCommit(newDev.Public(), nonceN)

	// The approving device pins what it was given when it offers its key.
	old := NewPairOld(commit)

	// A server in the middle wants the old device to show the same code as the
	// new device. It has to choose its key before it sees ours, and then it can
	// only grind nonces: none of them opens the commitment.
	mitm := NewPairKey()
	for i := 0; i < 5000; i++ {
		if _, err := old.Reveal(mitm.Public(), Random(16)); err == nil {
			t.Fatal("a nonce chosen after the offer opened the pinned commitment")
		}
	}
	// A commitment swapped in later does not matter either: the old device holds
	// the one it pinned (the engine never reads it again from the server).
	if !bytes.Equal(old.Commit(), commit) {
		t.Fatal("pinned commitment changed")
	}
	// The honest reveal works, and both sides get the same code and key.
	s1, err := old.Reveal(newDev.Public(), nonceN)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := newDev.Session(old.Public(), newDev.Public(), old.Public(), nonceN)
	if err != nil {
		t.Fatal(err)
	}
	if s1.Code() != s2.Code() {
		t.Fatalf("codes differ: %q %q", s1.Code(), s2.Code())
	}
	if got, err := s2.Open(s1.Seal([]byte("data key"))); err != nil || string(got) != "data key" {
		t.Fatal("sealed key did not open")
	}
	// The person types the code; spaces do not matter, a wrong number does.
	if !s1.CodeMatches(strings.ReplaceAll(s2.Code(), " ", "")) || !s1.CodeMatches(s2.Code()) {
		t.Error("the right code was refused")
	}
	if s1.CodeMatches("000 000") && s2.Code() != "000 000" || s1.CodeMatches("") || s1.CodeMatches(s2.Code()+"1") {
		t.Error("a wrong code was accepted")
	}
}

func TestKDFFloorAndCeiling(t *testing.T) {
	// The proof of concept: a server could make a client derive with 1 pass over 8 KiB.
	saved := minKDF
	defer func() { minKDF = saved }()
	minKDF = DefaultKDF()
	for _, k := range []proto.KDF{
		{Time: 1, MemoryKiB: 8, Threads: 1},
		{Time: 1, MemoryKiB: 64 * 1024, Threads: 4},
		{Time: 3, MemoryKiB: 1024, Threads: 4},
		{Time: 3, MemoryKiB: 64 * 1024, Threads: 0},
		{Time: 9, MemoryKiB: 64 * 1024, Threads: 4},
		{Time: 3, MemoryKiB: 1 << 20, Threads: 4},
	} {
		if ValidKDF(k) {
			t.Errorf("accepted %+v", k)
		}
	}
	if !ValidKDF(DefaultKDF()) || !ValidKDF(proto.KDF{Time: 4, MemoryKiB: 128 * 1024, Threads: 4}) {
		t.Error("refused a sane setting")
	}
	if KDFNotWeaker(proto.KDF{Time: 3, MemoryKiB: 64 * 1024}, proto.KDF{Time: 4, MemoryKiB: 64 * 1024}) {
		t.Error("a weaker setting passed the pin")
	}
}

func TestProofSignaturesAreBoundToChallengeActionAndData(t *testing.T) {
	dk := NewDataKey()
	pub := ProofKey(dk)
	ch := Random(32)
	sig := ProofSign(dk, ch, "password", []byte("data"))
	if !ProofVerify(pub, ch, "password", []byte("data"), sig) {
		t.Fatal("a good proof failed")
	}
	if ProofVerify(pub, Random(32), "password", []byte("data"), sig) || ProofVerify(pub, ch, "delete", []byte("data"), sig) ||
		ProofVerify(pub, ch, "password", []byte("other"), sig) || ProofVerify(ProofKey(NewDataKey()), ch, "password", []byte("data"), sig) {
		t.Fatal("a proof was accepted for something it does not cover")
	}
}
