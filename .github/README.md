# clang-retro TinyGo

[![built with clang-retro](https://clang-retro.github.io/assets/brand/badges/built-with.svg)](https://clang-retro.github.io/)

This is [TinyGo](https://tinygo.org), a Go compiler for small places,
built with the [clang-retro](https://github.com/clang-retro/llvm)
compiler. It runs Go programs on old systems that Go does not support.
AmigaOS (68000 to 68040) and 32-bit DOS work now, with garbage
collection, goroutines and `recover`. Other systems of clang-retro will
follow.

This page tells you only what the fork adds. The upstream TinyGo README
is in [README.md](../README.md).

## Get started

- [Build TinyGo and use the clang-retro targets](../docs/clang-retro.md)

## Documentation

- [Targets](../docs/clang-retro.md#targets)
- [How the port works](../docs/clang-retro.md#how-the-port-works)
- [Limits](../docs/clang-retro.md#limits)
- [Upstream TinyGo documentation](https://tinygo.org/docs/)

## License

TinyGo is under a BSD 3-Clause license. Refer to [LICENSE](../LICENSE).
