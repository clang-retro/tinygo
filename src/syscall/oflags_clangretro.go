//go:build clangretro

package syscall

// Open flags with values that differ between C libraries. These are the
// picolibc values.
const (
	O_EXCL = 0x0800
	O_SYNC = 0x2000
)
