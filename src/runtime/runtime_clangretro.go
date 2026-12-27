//go:build clangretro

package runtime

// The runtime for the systems of the clang-retro toolchain: MS-DOS, AmigaOS
// and other systems that have no Go port. The program uses only the C library
// of the toolchain sysroot (picolibc with the glue code of the system), so
// this file works for all of these systems.

import "unsafe"

// Zero-sized allocations get this address. The program never reads or writes
// memory through it.
const zeroSizeAllocPtr uintptr = 16

//export write
func libc_write(fd int32, buf unsafe.Pointer, count uint) int

//export exit
func libc_exit(code int32)

//export abort
func libc_abort()

//export malloc
func libc_malloc(size uintptr) unsafe.Pointer

//export clock_gettime
func libc_clock_gettime(clock int32, ts *timespec) int32

//export nanosleep
func libc_nanosleep(req, rem *timespec) int32

// The picolibc clock IDs.
const (
	clockRealtime  = 1
	clockMonotonic = 4
)

// timespec is the picolibc struct timespec: a 64-bit time_t and a long.
type timespec struct {
	tv_sec  int64
	tv_nsec int32
}

// Highest address of the stack of the main thread.
var stackTop uintptr

// The heap is one block from malloc. heapMaxSize is the size to request
// first. A target can change it with int-globals. When malloc cannot supply
// it, the runtime requests half of the size, until heapMinSize.
var heapMaxSize uintptr = 4 * 1024 * 1024

const heapMinSize = 32 * 1024

var heapStart, heapEnd uintptr

// main is the entry point for Go. The C startup code of the sysroot calls it.
// It initializes all packages and calls main.main().
//
// Parameters:
//   - argc: the number of command line arguments.
//   - argv: the C array of command line arguments.
//
//export main
func main(argc int32, argv *unsafe.Pointer) int32 {
	allocateHeap()
	setArgs(argc, argv)

	// Obtain the initial stack pointer right before calling the run()
	// function. The run function is in a separate (non-inlined) function so
	// that the stack pointer is correct.
	stackTop = getCurrentStackPointer()
	runMain()

	flushStdout()
	return 0
}

// Must be a separate function to get the correct stack pointer.
//
//go:noinline
func runMain() {
	run()
}

// setArgs sets the command line for os.Args. The Go heap is not ready yet, so
// the slice comes from malloc. When the build sets runtime.osArgs (as
// "tinygo test" does), those arguments stay.
//
// Parameters:
//   - argc: the number of command line arguments.
//   - argv: the C array of command line arguments.
func setArgs(argc int32, argv *unsafe.Pointer) {
	if argc <= 0 || osArgs != "" {
		return
	}
	buf := libc_malloc(uintptr(argc) * unsafe.Sizeof(""))
	if buf == nil {
		return
	}
	args = argvToStrings(unsafe.Slice((*string)(buf), argc), argv)
}

// allocateHeap gets the heap from malloc. It stops the program when it gets
// less than heapMinSize bytes.
func allocateHeap() {
	for size := heapMaxSize; size >= heapMinSize; size /= 2 {
		block := libc_malloc(size)
		if block == nil {
			continue
		}
		heapStart = align(uintptr(block))
		heapEnd = uintptr(block) + size
		heapMaxSize = size
		return
	}
	runtimeFatal("cannot allocate the heap")
}

// growHeap tries to make the heap larger. The heap is one malloc block, so it
// cannot grow.
func growHeap() bool {
	return false
}

// Standard output goes through a small buffer, because each call to write is
// slow on these systems.
var stdoutBuf [128]byte
var stdoutLen int

func putchar(c byte) {
	stdoutBuf[stdoutLen] = c
	stdoutLen++
	if c == '\n' || stdoutLen == len(stdoutBuf) {
		flushStdout()
	}
}

// flushStdout writes the buffered standard output.
func flushStdout() {
	if stdoutLen > 0 {
		libc_write(1, unsafe.Pointer(&stdoutBuf[0]), uint(stdoutLen))
		stdoutLen = 0
	}
}

func buffered() int {
	return 0
}

func getchar() byte {
	return 0
}

func exit(code int) {
	flushStdout()
	libc_exit(int32(code))
}

func abort() {
	flushStdout()
	libc_abort()
}

// The ticks are nanoseconds.
func ticksToNanoseconds(ticks timeUnit) int64 {
	return int64(ticks)
}

func nanosecondsToTicks(ns int64) timeUnit {
	return timeUnit(ns)
}

// getTime returns the time of clock in nanoseconds.
func getTime(clock int32) int64 {
	var ts timespec
	libc_clock_gettime(clock, &ts)
	return ts.tv_sec*1000_000_000 + int64(ts.tv_nsec)
}

func ticks() timeUnit {
	return timeUnit(getTime(clockMonotonic))
}

func sleepTicks(d timeUnit) {
	ts := timespec{
		tv_sec:  int64(d) / 1000_000_000,
		tv_nsec: int32(int64(d) % 1000_000_000),
	}
	libc_nanosleep(&ts, nil)
}

//go:linkname now time.now
func now() (sec int64, nsec int32, mono int64) {
	t := getTime(clockRealtime)
	sec = t / 1000_000_000
	nsec = int32(t % 1000_000_000)
	mono = nanotime()
	return
}

// These systems run one thread, so there is nothing to pin.
//
//go:linkname procPin sync/atomic.runtime_procPin
func procPin() {
}

//go:linkname procUnpin sync/atomic.runtime_procUnpin
func procUnpin() {
}

func hardwareRand() (n uint64, ok bool) {
	return 0, false
}
