package sync_test

import "github.com/IAMichan/atrium/core/internal/sync/crypt"

// Tests use a cheap password hashing; the floor a real client enforces is lowered here only.
func init() { crypt.LowerKDFFloorForTests(crypt.TestKDF()) }
