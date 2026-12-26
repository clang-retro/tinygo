//go:build darwin || linux

package runtime

import "unsafe"

// argvToStrings converts the C argument vector to Go strings. The strings
// share the memory of the C strings.
//
// Parameters:
//   - args: the slice that receives the strings. Its length is argc.
//   - argv: the C array of len(args) pointers to zero-terminated strings.
func argvToStrings(args []string, argv *unsafe.Pointer) []string {
	for i := range args {
		// Convert the C string to a Go string.
		length := strlen(*argv)
		arg := (*_string)(unsafe.Pointer(&args[i]))
		arg.length = length
		arg.ptr = (*byte)(*argv)
		// This is the Go equivalent of "argv++" in C.
		argv = (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(argv), unsafe.Sizeof(argv)))
	}
	return args
}
