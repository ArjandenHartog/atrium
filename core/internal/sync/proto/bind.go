package proto

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"sort"
)

// bind joins parts so that no two different lists give the same bytes.
func bind(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = binary.BigEndian.AppendUint32(out, uint32(len(p)))
		out = append(out, p...)
	}
	return out
}

func b(v bool) []byte {
	if v {
		return []byte{1}
	}
	return []byte{0}
}

func j(v any) []byte { x, _ := json.Marshal(v); return x }

// The Bind methods say what a proof of the data key covers: the data of the request.

func (r SetPasswordRequest) Bind() []byte {
	return bind(r.Salt, j(r.KDF), r.AuthKey, r.WrappedKey, b(r.RevokeOthers))
}

func (r SetRecoveryRequest) Bind() []byte { return bind(r.RecoveryAuth, r.RecoveryBlob) }

// StageHash is the hash over staged records. The server computes the same over what it holds,
// so a commit only swaps in exactly what the device meant to send.
func StageHash(items []PushItem) []byte {
	l := append([]PushItem(nil), items...)
	sort.Slice(l, func(i, k int) bool { return l[i].ID < l[k].ID })
	h := sha256.New()
	for _, it := range l {
		h.Write(bind([]byte(it.ID), it.Blob))
	}
	return h.Sum(nil)
}

func (r DeleteAccountRequest) Bind() []byte { return bind([]byte("delete")) }

func (r RekeyCommitRequest) Bind() []byte {
	return bind([]byte(r.ID), j(r.Count), r.StageHash, j(r.AtRev), r.Salt, j(r.KDF), r.AuthKey, r.WrappedKey, r.KeyCheck,
		r.ProofKey, r.RecoveryAuth, r.RecoveryBlob, b(r.RevokeOthers))
}
