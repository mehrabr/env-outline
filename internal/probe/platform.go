package probe

import (
	"os"
	"runtime"
)

// Platform reports the v0 platform boundary: linux, macos, container, or
// unsupported. Container is a Linux refinement (it never replaces macos).
func Platform() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "linux":
		if inContainer() {
			return "container"
		}
		return "linux"
	default:
		return "unsupported"
	}
}

// inContainer uses the cheapest reliable signals. A definitive marker file or a
// declared container env var is enough; cgroup parsing is not worth the cost.
func inContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	if os.Getenv("container") != "" {
		return true
	}
	return false
}
