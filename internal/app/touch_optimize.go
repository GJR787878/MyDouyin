package app

import "time"

// touchOptimize is meaningful for the Douyin surface only: a touchscreen sends
// finger taps as a pointer that never hovers, so controls that rely on hover
// need a click/tap path there. Other modes are left exactly as they were.
func (a *app) touchUI() bool {
	return a.touchOptimize && a.mode == modeDouyin
}

// stageHideAfter keeps the Douyin stage controls up longer in touch mode: a
// finger cannot wake them just by moving over the picture without also
// clicking it, so give the user time to reach a control or read the caption.
func (a *app) stageHideAfter() time.Duration {
	if a.touchUI() {
		return 6 * time.Second
	}
	return controlsHideAfter
}
