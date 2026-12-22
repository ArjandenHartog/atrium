//go:build unix

package media

import "golang.org/x/sys/unix"

// freeSpace is what a normal user may still write to the file system of dir.
func freeSpace(dir string) (uint64, bool) {
	var st unix.Statfs_t
	if err := unix.Statfs(dir, &st); err != nil {
		return 0, false
	}
	return uint64(st.Bavail) * uint64(st.Bsize), true // #nosec G115 -- sizes are not negative
}
