package app

import (
	"os/exec"
	"strings"
	"sync"
)

// defaultTouchOptimize turns the Douyin touch-screen optimizations on by
// itself where macOS reports a touchscreen (as on the ported tablet), while a
// mouse-only Mac keeps the ordinary desktop behaviour until the user opts in.
var defaultTouchOptimize = sync.OnceValue(func() bool {
	out, err := exec.Command("/usr/sbin/ioreg", "-l", "-w", "0").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "touchscreen")
})
