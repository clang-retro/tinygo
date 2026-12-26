//go:build clangretro

package syscall

// Is reports whether the C library error number e matches one of the
// portable errors of the os package (os.ErrNotExist and the like).
//
// Parameters:
//   - target: the error to compare with.
func (e Errno) Is(target error) bool {
	switch target.Error() {
	case "permission denied":
		return e == EACCES || e == EPERM
	case "file already exists":
		return e == EEXIST
	case "file does not exist":
		return e == ENOENT
	}
	return false
}
