//go:build !(darwin || (linux && !baremetal && !tinygo.wasm && !tinygo.libcos))

package os

func epipecheck(file *File, e error) {}
