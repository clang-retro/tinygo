//go:build (linux && !baremetal && !tinygo.wasm && !tinygo.libcos) || darwin || windows

package runtime

func init() {
	if godebugEnvEnabled() {
		godebugStartup = startupEnv("GODEBUG")
	}
}
