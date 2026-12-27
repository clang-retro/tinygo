//go:build clangretro

package os

import (
	"io"
	"syscall"
)

// openFileNoMount opens a file through the C library of the system. DevNull
// does not exist on the clang-retro systems, so it stays a null device.
//
// Parameters:
//   - name: the file name, in the syntax of the system.
//   - flag: the open flags, as for OpenFile.
func openFileNoMount(name string, flag int) (*File, error) {
	if name == DevNull {
		return openNullDevice(name, flag)
	}
	fd, err := syscall.Open(name, flag, 0666)
	if err != nil {
		return nil, &PathError{Op: "open", Path: name, Err: err}
	}
	return &File{&file{
		handle:     libcFileHandle(fd),
		name:       name,
		appendMode: flag&O_APPEND != 0,
	}}, nil
}

// libcFileHandle is a file descriptor of the C library.
type libcFileHandle int

// Read reads up to len(b) bytes. It returns io.EOF at the end of the file.
func (f libcFileHandle) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	n, err := syscall.Read(int(f), b)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}

// ReadAt reads up to len(b) bytes at offset. The C library has no pread, so
// it moves the file position and then moves it back.
func (f libcFileHandle) ReadAt(b []byte, offset int64) (int, error) {
	return f.atOffset(offset, func() (int, error) { return f.Read(b) })
}

// Write writes b to the file.
func (f libcFileHandle) Write(b []byte) (int, error) {
	return syscall.Write(int(f), b)
}

// WriteAt writes b at offset, and then moves the file position back.
func (f libcFileHandle) WriteAt(b []byte, offset int64) (int, error) {
	return f.atOffset(offset, func() (int, error) { return f.Write(b) })
}

// atOffset runs op with the file position at offset, and then sets the file
// position back to its old value.
//
// Parameters:
//   - offset: the absolute file position for op.
//   - op: the read or write operation.
func (f libcFileHandle) atOffset(offset int64, op func() (int, error)) (int, error) {
	old, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, err
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return 0, err
	}
	n, err := op()
	if _, seekErr := f.Seek(old, io.SeekStart); err == nil {
		err = seekErr
	}
	return n, err
}

// Seek sets the file position. whence is io.SeekStart, io.SeekCurrent or
// io.SeekEnd.
func (f libcFileHandle) Seek(offset int64, whence int) (int64, error) {
	return syscall.Seek(int(f), offset, whence)
}

// Sync writes the buffered data of the file to the disk.
func (f libcFileHandle) Sync() error {
	return syscall.Fsync(int(f))
}

// Close closes the file descriptor.
func (f libcFileHandle) Close() error {
	return syscall.Close(int(f))
}
