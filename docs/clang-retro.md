# TinyGo on clang-retro

This document tells you how to build TinyGo with the clang-retro LLVM, how to
use the clang-retro targets, and how the port works.

## Targets

| Target          | System      | CPU                  | Emulator for tests |
|-----------------|-------------|----------------------|--------------------|
| `amigaos`       | AmigaOS     | 68000 and later      | vamos              |
| `amigaos-68020` | AmigaOS     | 68020 and later      | vamos              |
| `amigaos-68040` | AmigaOS     | 68040 and later      | vamos              |
| `msdos`         | 32-bit DOS  | 386 and later, x87   | DOSBox             |

All targets have these features:

- The garbage collector (conservative, mark and sweep).
- Goroutines and channels (the `tasks` scheduler).
- `defer`, `panic` and `recover`.
- `time.Sleep`, `time.Now` and timers.
- Output to the console with `fmt` and `os.Stdout`.
- The command line in `os.Args`.
- Files through the C library: `os.Open`, `os.Create`, `os.OpenFile`,
  `os.ReadFile`, `os.WriteFile`, and `Read`, `Write`, `ReadAt`, `WriteAt`,
  `Seek`, `Sync` and `Close` on a file. File names use the syntax of the
  system (for example `DH0:S/Startup-Sequence` or `C:\AUTOEXEC.BAT`).

## Requirements

- Go 1.26 or later.
- The clang-retro toolchain package, for the sysroots and the system linkers.
  Get `clang-retro-linux-x86_64.tar.xz` from the
  [nightly release](https://github.com/clang-retro/toolchain/releases/tag/nightly).
- A build of the clang-retro LLVM (LLVM 24) with clang and lld, as static
  libraries.

## Build TinyGo

1. Clone the clang-retro LLVM. A shallow clone is sufficient:

   ```sh
   git clone --depth 1 https://github.com/clang-retro/llvm
   ```

2. Configure LLVM. Use the settings in `.github/workflows/clang-retro.yml`.
   Make sure that the target list includes `M68k` in
   `LLVM_EXPERIMENTAL_TARGETS_TO_BUILD`.

3. Build the LLVM libraries that TinyGo needs:

   ```sh
   make $PWD/llvm-build LLVM_BUILDDIR=$PWD/llvm-build LLVM_TAG=llvm24
   ```

4. Remove `libclang.so` from `llvm-build/lib`. If it stays, TinyGo links it
   dynamically.

5. Build TinyGo:

   ```sh
   make tinygo LLVM_BUILDDIR=$PWD/llvm-build CLANG_SRC=$PWD/llvm/clang \
       LLD_SRC=$PWD/llvm/lld LLVM_TAG=llvm24
   ```

6. Copy `llvm-build/bin/lld` to the `bin` folder of the toolchain package, in
   place of `lld`. TinyGo uses link-time optimization, so the linker must have
   the same code generator as TinyGo. Do this step until the
   toolchain package contains the same LLVM commit.

## Use a target

1. Tell TinyGo where the toolchain package is. Do one of these steps:
   - Set `CLANGRETRO` to the toolchain folder.
   - Put the `bin` folder of the toolchain in `PATH`.
2. Build the program:

   ```sh
   tinygo build -target=amigaos -o hello ./hello
   tinygo build -target=msdos -o hello.exe ./hello
   ```

3. Run the program on the system, or in an emulator:

   ```sh
   vamos -C 68000 hello
   dosbox hello.exe
   ```

## Run the tests

The script `misc/clangretro/run-tests.sh` builds the programs in
`testdata/clangretro`, runs them in an emulator and compares the output with
`expected.txt`:

```sh
CLANGRETRO=/path/to/clang-retro-linux-x86_64 \
    misc/clangretro/run-tests.sh amigaos amigaos-68020 amigaos-68040 msdos
```

You must install vamos (`pip install amitools machine68k greenlet`) and DOSBox.

The `clang-retro` workflow runs this script. On a pull request, it tests only
the targets that the changes affect. On a push to `main`, it tests all
targets. The workflow keeps the LLVM build in the cache, with the LLVM commit
as the key.

## How the port works

### Target files

- `targets/clangretro.json` has the settings that all clang-retro targets
  share. It sets `GOOS=linux` and the build tags `clangretro` and
  `tinygo.libcos`.
- Each system has a target file that inherits from `clangretro.json`. It sets
  the LLVM triple, the CPU, the sysroot and the assembly files.
- `{clang-retro}` in a target file is the toolchain folder.

### Linker

The linker flavor `clang-retro` links through the clang-retro `clang` driver.
The driver knows the system linker, the start-up code and the libraries for
each system. TinyGo puts each linker option behind `-Wl,`, because the driver
must not compile the bitcode files again.

The DOS linker (`omf-ld`) links LE programs with the lld ELF linker, so it can
do link-time optimization. LTO makes the DOS programs approximately 15%
smaller.

The target option `"no-lto": true` is for a linker that cannot do LTO. With
this option, TinyGo generates machine code for the program and does not give
LTO options to the linker. No clang-retro target uses it at this time.

### Runtime

`src/runtime/runtime_clangretro.go` is the runtime for all clang-retro
targets. It uses only these C library functions: `write`, `exit`, `abort`,
`malloc`, `clock_gettime` and `nanosleep`. The `os` package also uses
`open`, `read`, `lseek`, `fsync` and `close`. The heap starts at 4 MB. If
`malloc` cannot supply 4 MB, the runtime tries half the size, down to 32 KB.

The C start-up code calls `main` with `argc` and `argv`. The Go heap is not
ready at that time, so the runtime puts the `os.Args` slice in memory from
`malloc`.

`src/os/file_libc_clangretro.go` opens files with the C library. `/dev/null`
does not exist on these systems, so it stays a null device. The flags
`O_EXCL` and `O_SYNC` have the picolibc values
(`src/syscall/oflags_clangretro.go`).

The build tag `tinygo.libcos` means "the system is available only through the
C library". It replaces the tag `nintendoswitch` in the shared files of
`syscall`, `os` and `runtime`.

### 68k support

- The Go architecture is `mips` (32-bit, big-endian), with the build tag
  `m68k`. The files for MIPS exclude `m68k`.
- `src/runtime/asm_m68k.S` scans the registers for the garbage collector and
  does the long jump for `recover`.
- `src/internal/task/task_stack_m68k.S` switches between goroutine stacks.
- `compiler/defer.go` has the 68k code for the `setjmp` part of `recover`.
  AmigaOS uses A5 as the frame pointer and A4 as the base pointer, so the
  jump buffer keeps A4, A5 and A6.
- The 68k ABI aligns pointers to 2 bytes. The compile-time interpreter uses
  the ABI alignment for the words of the GC layout, as the compiler does.

### LLVM fixes

The port found these bugs in the M68k back end of LLVM. The clang-retro LLVM
has the fixes:

- `llvm.returnaddress` and `llvm.frameaddress` caused a crash.
- With `fastcc`, the caller and the callee used different registers for a
  hidden struct-return pointer.
- On the 68020 and later, a PC-relative address in the full extension word
  format was 2 bytes short.
- A copy of SP that must keep the condition codes gave the wrong value.

## Limits

These items do not work, or are not available yet:

- **Directories and file information.** `os.Stat`, `os.ReadDir`,
  `os.Remove`, `os.Rename` and `os.Mkdir` are not available yet. They need a
  translation from the picolibc `struct stat` to the Go types.
- **Environment variables on AmigaOS.** AmigaOS keeps variables in `ENV:`.
  In the vamos tests, `os.Getenv` returns empty strings. The tests did not
  examine a real AmigaOS system. `os.Getenv` works on DOS.
- **Threads.** AmigaOS and DOS have no threads that TinyGo can use. Goroutines
  run on one thread with the `tasks` scheduler.
- **Signals and `os/exec`.** The systems do not have them.
- **Crypto random numbers.** The systems have no hardware random source, and
  the runtime has no other source of entropy. Do not use `crypto/rand` on
  these targets.
- **The precise garbage collector.** The targets use the conservative
  collector.
