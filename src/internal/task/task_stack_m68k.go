//go:build scheduler.tasks && m68k

package task

import "unsafe"

// calleeSavedRegs is the list of registers that must be saved and restored when
// switching between tasks. task_stack_m68k.S relies on the exact layout of
// this struct: movem stores d2-d7 and then a2-a6 from the lowest address up,
// and rts takes pc after them.
type calleeSavedRegs struct {
	d2 uintptr
	d3 uintptr
	d4 uintptr
	d5 uintptr
	d6 uintptr
	d7 uintptr
	a2 uintptr
	a3 uintptr
	a4 uintptr
	a5 uintptr
	a6 uintptr

	pc uintptr
}

// archInit runs architecture-specific setup for the goroutine startup.
//
// r is the register area at the top of the new stack, fn is the goroutine
// start wrapper and args is the pointer to its arguments.
func (s *state) archInit(r *calleeSavedRegs, fn uintptr, args unsafe.Pointer) {
	// Store the initial sp for the startTask function (implemented in assembly).
	s.sp = uintptr(unsafe.Pointer(r))

	// The first resume of the goroutine pops these registers and returns to
	// tinygo_startTask, which calls the function in a2 with the argument in
	// a3. The function is a compiler-generated wrapper that loads the
	// arguments out of a struct pointer (createGoroutineStartWrapper in
	// compiler/goroutine.go).
	r.pc = uintptr(unsafe.Pointer(&startTask))
	r.a2 = fn
	r.a3 = uintptr(args)
}
