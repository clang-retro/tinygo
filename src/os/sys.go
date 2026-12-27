//go:build !(linux && !baremetal && !tinygo.wasm && !tinygo.libcos)

package os

func Hostname() (name string, err error) {
	return "", ErrNotImplemented
}
