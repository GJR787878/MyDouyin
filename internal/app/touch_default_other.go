//go:build !darwin

package app

// defaultTouchOptimize leaves touch-screen optimizations off on desktop
// platforms without a touch display; the setting can still be turned on.
func defaultTouchOptimize() bool { return false }
