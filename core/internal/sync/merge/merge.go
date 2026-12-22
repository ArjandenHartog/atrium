// Package merge is the conflict-free part of sync: a hybrid logical clock and
// a record that merges field by field. Merging is commutative, associative
// and idempotent, so devices that exchange records in any order, any number
// of times, end up identical.
package merge

import (
	"bytes"
	"encoding/json"
	"sync"
	"time"
)

// Stamp is a hybrid logical clock value. Order: wall, counter, device.
type Stamp struct {
	Wall    int64  `json:"w"`
	Counter uint32 `json:"c,omitempty"`
	Device  string `json:"d,omitempty"`
}

func (s Stamp) IsZero() bool { return s.Wall == 0 && s.Counter == 0 && s.Device == "" }

func (s Stamp) Compare(o Stamp) int {
	switch {
	case s.Wall != o.Wall:
		return cmp(s.Wall, o.Wall)
	case s.Counter != o.Counter:
		return cmp(int64(s.Counter), int64(o.Counter))
	case s.Device != o.Device:
		if s.Device < o.Device {
			return -1
		}
		return 1
	}
	return 0
}

func (s Stamp) After(o Stamp) bool { return s.Compare(o) > 0 }

func cmp(a, b int64) int {
	if a < b {
		return -1
	}
	return 1
}

// Clock hands out stamps that always grow, even when the wall clock is wrong:
// a device that is behind catches up with what it has seen, a device that is
// ahead keeps its edits ordered after what it has seen. Edits that are made
// without seeing each other are ordered by the (possibly wrong) wall time.
type Clock struct {
	mu     sync.Mutex
	device string
	last   Stamp
	now    func() time.Time
}

func NewClock(device string, last Stamp) *Clock {
	return &Clock{device: device, last: last, now: time.Now}
}

// SetNow replaces the wall clock; tests use it to play with clock skew.
func (c *Clock) SetNow(f func() time.Time) { c.now = f }

func (c *Clock) Last() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

func (c *Clock) Now() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	wall := c.now().UnixMilli()
	if wall > c.last.Wall {
		c.last = Stamp{Wall: wall, Device: c.device}
	} else {
		c.last = Stamp{Wall: c.last.Wall, Counter: c.last.Counter + 1, Device: c.device}
	}
	return c.last
}

// Observe takes in a stamp seen in someone else's record.
func (c *Clock) Observe(s Stamp) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s.Wall > c.last.Wall || (s.Wall == c.last.Wall && s.Counter > c.last.Counter) {
		c.last = Stamp{Wall: s.Wall, Counter: s.Counter, Device: c.device}
	}
}

// Field is one value with the stamp of the edit that set it. Nil V is "unset".
type Field struct {
	V json.RawMessage `json:"v,omitempty"`
	H Stamp           `json:"h"`
}

// Record is one synced item. Del is the stamp of its deletion: a field older
// than Del is gone, a field newer than Del brings the record back.
type Record struct {
	Type   string           `json:"t"`
	Key    string           `json:"k"`
	Fields map[string]Field `json:"f,omitempty"`
	Del    *Stamp           `json:"x,omitempty"`
}

func New(typ, key string) *Record { return &Record{Type: typ, Key: key, Fields: map[string]Field{}} }

func (r *Record) Clone() *Record {
	c := &Record{Type: r.Type, Key: r.Key, Fields: make(map[string]Field, len(r.Fields))}
	for k, f := range r.Fields {
		c.Fields[k] = f
	}
	if r.Del != nil {
		d := *r.Del
		c.Del = &d
	}
	return c
}

// Merge returns the join of a and b.
func Merge(a, b *Record) *Record {
	out := a.Clone()
	for name, f := range b.Fields {
		if cur, ok := out.Fields[name]; !ok || f.H.After(cur.H) {
			out.Fields[name] = f
		}
	}
	if b.Del != nil && (out.Del == nil || b.Del.After(*out.Del)) {
		d := *b.Del
		out.Del = &d
	}
	return out
}

// Set stamps a new value for a field (nil unsets it).
func (r *Record) Set(name string, v json.RawMessage, h Stamp) {
	r.Fields[name] = Field{V: v, H: h}
}

// Delete marks the record deleted at h.
func (r *Record) Delete(h Stamp) { r.Del = &h }

// Live returns the field values that count: those newer than a deletion.
// ok is false when the record is deleted (no field is newer than Del).
func (r *Record) Live() (vals map[string]json.RawMessage, ok bool) {
	vals = map[string]json.RawMessage{}
	for name, f := range r.Fields {
		if r.Del != nil && !f.H.After(*r.Del) {
			continue
		}
		if f.V != nil {
			vals[name] = f.V
		}
		ok = true
	}
	if r.Del == nil {
		return vals, true
	}
	return vals, ok
}

// Max is the newest stamp in the record.
func (r *Record) Max() Stamp {
	var m Stamp
	for _, f := range r.Fields {
		if f.H.After(m) {
			m = f.H
		}
	}
	if r.Del != nil && r.Del.After(m) {
		m = *r.Del
	}
	return m
}

// Canonical is a stable encoding: equal records give equal bytes.
func (r *Record) Canonical() []byte {
	b, err := json.Marshal(r) // map keys are sorted by encoding/json
	if err != nil {
		panic(err)
	}
	return b
}

func Equal(a, b *Record) bool { return bytes.Equal(a.Canonical(), b.Canonical()) }
