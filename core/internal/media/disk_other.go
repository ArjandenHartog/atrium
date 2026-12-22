//go:build !windows && !unix

package media

// freeSpace is not known on this system, so the free-space check lets downloads through.
func freeSpace(string) (uint64, bool) { return 0, false }
