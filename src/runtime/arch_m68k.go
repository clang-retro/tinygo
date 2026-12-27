//go:build m68k

package runtime

// The Motorola 68000 family. The standard library has no GOARCH for it, so
// TinyGo builds the standard library for big-endian 32-bit MIPS, which has the
// same byte order and word size.
const GOARCH = "mips"

// The bitness of the CPU (e.g. 8, 32, 64).
const TargetBits = 32

// The defer frame keeps a4, a5 and a6. Depending on the system, these can be
// the frame pointer or a base register. Refer to createCheckpoint in
// compiler/defer.go.
const deferExtraRegs = 3

const callInstSize = 6 // "jsr someFunction" with an absolute long address is 6 bytes

// The M68k ABI aligns most types to 2 bytes. Heap objects get 4 bytes, so
// that 32-bit loads and stores are fast on the 68020 and later.
func align(ptr uintptr) uintptr {
	return (ptr + 3) &^ 3
}

func getCurrentStackPointer() uintptr {
	return uintptr(stacksave())
}
