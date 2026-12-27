//go:build baremetal || (tinygo.wasm && !tinygo.wasi) || (tinygo.libcos && !clangretro)

package os

// openFileNoMount opens a file that is not in a mounted file system. Only
// DevNull is available.
//
// Parameters:
//   - name: the file name.
//   - flag: the open flags, as for OpenFile.
func openFileNoMount(name string, flag int) (*File, error) {
	return openNullDevice(name, flag)
}
