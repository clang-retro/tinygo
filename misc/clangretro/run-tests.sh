#!/usr/bin/env bash
# Build the clang-retro test programs for one or more targets, run them in an
# emulator and compare the output with the expected output.
#
# Usage: misc/clangretro/run-tests.sh TARGET...
#   TARGET  A TinyGo target: amigaos, amigaos-68020, amigaos-68040 or msdos.
#
# Environment:
#   TINYGO      The tinygo binary (default: build/tinygo).
#   CLANGRETRO  The clang-retro toolchain directory.
#
# The script needs vamos (from amitools) for AmigaOS and DOSBox for DOS.
# It exits with status 1 when a test fails.
set -euo pipefail

TINYGO=${TINYGO:-build/tinygo}
TESTS=(basics runtime files)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=0

# run_amiga BINARY CPU: run an AmigaOS binary in vamos on a CPU model, in the
# folder of the binary, with the arguments "a b".
run_amiga() {
	(cd "$(dirname "$1")" && timeout 300 vamos -C "$2" "$1" a b)
}

# run_dos BINARY: run a DOS binary in DOSBox, with the arguments "a b", and
# print its output.
# DOSBox cannot write to the host stdout, so the program writes to a file.
run_dos() {
	local dir
	dir=$(dirname "$1")
	cp "$1" "$dir/TEST.EXE"
	SDL_VIDEODRIVER=dummy timeout 300 dosbox -c "mount c $dir" -c "c:" \
		-c "TEST.EXE a b > OUT.TXT" -c exit >/dev/null 2>&1 || true
	tr -d '\r' <"$dir/OUT.TXT"
}

for target in "$@"; do
	for test in "${TESTS[@]}"; do
		mkdir -p "$work/$target-$test"
		bin="$work/$target-$test/prog"
		echo "== $target $test"
		"$TINYGO" build -target="$target" -o "$bin" "./testdata/clangretro/$test"
		case "$target" in
		amigaos) out=$(run_amiga "$bin" 68000 || true) ;;
		amigaos-*) out=$(run_amiga "$bin" "${target#amigaos-}" || true) ;;
		msdos) out=$(run_dos "$bin") ;;
		*) echo "unknown target: $target"; exit 2 ;;
		esac
		if diff -u "testdata/clangretro/$test/expected.txt" <(printf '%s\n' "$out"); then
			echo "PASS"
		else
			echo "FAIL"
			failed=1
		fi
	done
done
exit $failed
