//go:build !js && !tinygo.wasi && !windows && !clangretro

package syscall

func (e Errno) Is(target error) bool { return false }
