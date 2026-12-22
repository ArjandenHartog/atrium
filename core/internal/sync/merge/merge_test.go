package merge

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"
)

func raw(s string) json.RawMessage { return json.RawMessage(`"` + s + `"`) }

func TestConcurrentEditsOfDifferentFieldsBothSurvive(t *testing.T) {
	base := New("chat", "k")
	a, b := base.Clone(), base.Clone()
	a.Set("pinned", json.RawMessage(`true`), Stamp{Wall: 10, Device: "a"})
	b.Set("muted", json.RawMessage(`5`), Stamp{Wall: 11, Device: "b"})
	m := Merge(a, b)
	v, ok := m.Live()
	if !ok || string(v["pinned"]) != "true" || string(v["muted"]) != "5" {
		t.Fatalf("lost an edit: %v", v)
	}
}

func TestSameFieldLastWriterWinsAndTiesAreStable(t *testing.T) {
	a, b := New("t", "k"), New("t", "k")
	a.Set("n", raw("x"), Stamp{Wall: 5, Device: "a"})
	b.Set("n", raw("y"), Stamp{Wall: 5, Device: "b"})
	ab, ba := Merge(a, b), Merge(b, a)
	if !Equal(ab, ba) {
		t.Fatal("merge is not commutative")
	}
	if v, _ := ab.Live(); string(v["n"]) != `"y"` {
		t.Fatalf("tie must go to the higher device id, got %s", v["n"])
	}
}

func TestTombstoneAndResurrection(t *testing.T) {
	r := New("t", "k")
	r.Set("n", raw("x"), Stamp{Wall: 1})
	gone := r.Clone()
	gone.Delete(Stamp{Wall: 5})
	if _, ok := Merge(r, gone).Live(); ok {
		t.Fatal("deleted record is alive")
	}
	back := gone.Clone()
	back.Set("n", raw("again"), Stamp{Wall: 9})
	v, ok := Merge(r, back).Live()
	if !ok || string(v["n"]) != `"again"` {
		t.Fatalf("a newer edit must bring the record back: %v %v", v, ok)
	}
	// An edit that was made before the delete stays deleted, whatever the order.
	stale := r.Clone()
	stale.Set("n", raw("old"), Stamp{Wall: 4})
	if _, ok := Merge(stale, gone).Live(); ok {
		t.Fatal("an older edit resurrected a deleted record")
	}
}

func TestMergeIsOrderIndependent(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var recs []*Record
	for i := 0; i < 8; i++ {
		r := New("t", "k")
		for j := 0; j < 3; j++ {
			r.Set([]string{"a", "b", "c"}[rng.Intn(3)], raw(string(rune('a'+rng.Intn(20)))),
				Stamp{Wall: int64(rng.Intn(30)), Counter: uint32(rng.Intn(3)), Device: string(rune('a' + i))})
		}
		if rng.Intn(3) == 0 {
			r.Delete(Stamp{Wall: int64(rng.Intn(30)), Device: "z"})
		}
		recs = append(recs, r)
	}
	want := recs[0]
	for _, r := range recs[1:] {
		want = Merge(want, r)
	}
	for trial := 0; trial < 50; trial++ {
		rng.Shuffle(len(recs), func(i, j int) { recs[i], recs[j] = recs[j], recs[i] })
		got := recs[0]
		for _, r := range recs[1:] {
			got = Merge(got, r)
			got = Merge(got, r) // idempotent
		}
		if !Equal(got, want) {
			t.Fatal("different order gave a different result")
		}
	}
}

func TestClockSkewDoesNotLoseSeenData(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	ahead := NewClock("a", Stamp{})
	ahead.SetNow(func() time.Time { return t0.Add(48 * time.Hour) }) // a clock two days fast
	behind := NewClock("b", Stamp{})
	behind.SetNow(func() time.Time { return t0 })

	rec := New("t", "k")
	rec.Set("n", raw("from-fast"), ahead.Now())
	// The slow device pulls the record, then edits it: its edit is later in cause,
	// so it must win although its wall clock says otherwise.
	behind.Observe(rec.Max())
	edit := rec.Clone()
	edit.Set("n", raw("from-slow"), behind.Now())
	v, _ := Merge(rec, edit).Live()
	if string(v["n"]) != `"from-slow"` {
		t.Fatalf("an edit made after seeing the other lost: %s", v["n"])
	}
	// And a clock that jumps backwards never hands out a smaller stamp.
	a, b := behind.Now(), behind.Now()
	if !b.After(a) {
		t.Fatal("clock went backwards")
	}
}

func TestReorderedDeliveryOfOneRecord(t *testing.T) {
	v1, v2, v3 := New("t", "k"), New("t", "k"), New("t", "k")
	v1.Set("n", raw("1"), Stamp{Wall: 1})
	v2 = Merge(v1, v2)
	v2.Set("n", raw("2"), Stamp{Wall: 2})
	v3 = Merge(v2, v3)
	v3.Set("n", raw("3"), Stamp{Wall: 3})
	late := Merge(Merge(v3, v1), v2) // old versions arrive after the newest
	if v, _ := late.Live(); string(v["n"]) != `"3"` {
		t.Fatalf("an old version overwrote a new one: %s", v["n"])
	}
}
