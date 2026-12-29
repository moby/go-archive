//go:build !linux

package compression

import "os/exec"

// dropPrivileges is not implemented on this platform.
func dropPrivileges(*exec.Cmd) bool {
	return false
}
