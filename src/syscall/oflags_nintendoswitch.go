//go:build nintendoswitch

package syscall

// Open flags with values that differ between C libraries.
const (
	O_EXCL = 0200
	O_SYNC = 010000
)
