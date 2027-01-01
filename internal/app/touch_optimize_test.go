package app

import (
	"testing"
	"time"

	"douyin/internal/dy"
	"github.com/egoist/mygo/ui"
)

func TestTouchUIIsDouyinOnly(t *testing.T) {
	cases := []struct {
		mode  appMode
		touch bool
		want  bool
	}{
		{modeDouyin, true, true},
		{modeDouyin, false, false},
		{modeTikTok, true, false},
		{modeBili, true, false},
	}
	for _, tc := range cases {
		a := &app{mode: tc.mode, touchOptimize: tc.touch}
		if got := a.touchUI(); got != tc.want {
			t.Errorf("touchUI(mode=%v touch=%v) = %v, want %v", tc.mode, tc.touch, got, tc.want)
		}
	}
}

func TestStageHideAfterTouchMode(t *testing.T) {
	a := &app{mode: modeDouyin, touchOptimize: true}
	if got := a.stageHideAfter(); got != 6*time.Second {
		t.Fatalf("touch stage hide = %v, want 6s", got)
	}
	a.touchOptimize = false
	if got := a.stageHideAfter(); got != controlsHideAfter {
		t.Fatalf("mouse stage hide = %v, want %v", got, controlsHideAfter)
	}
	a.touchOptimize = true
	a.mode = modeTikTok
	if got := a.stageHideAfter(); got != controlsHideAfter {
		t.Fatalf("TikTok stage hide = %v, want %v (touch mode is Douyin-only)", got, controlsHideAfter)
	}
}

func TestTouchStageStaysUpLonger(t *testing.T) {
	now := time.Now()
	h := stageHUD{}
	show, hideIn := h.want(now, 0, 0, false, false, false, 6*time.Second)
	if !show || hideIn != 6*time.Second || !h.visible {
		t.Fatalf("initial: show=%v hideIn=%v visible=%v", show, hideIn, h.visible)
	}
	show, hideIn = h.want(now.Add(3*time.Second), 0, 0, false, false, false, 6*time.Second)
	if !show || hideIn != 3*time.Second {
		t.Fatalf("at 3s: show=%v hideIn=%v", show, hideIn)
	}
	show, _ = h.want(now.Add(7*time.Second), 0, 0, false, false, false, 6*time.Second)
	if show || h.visible {
		t.Fatalf("at 7s: show=%v visible=%v, want hidden", show, h.visible)
	}
}

func TestTouchOptimizeSettingDefaultAndOverride(t *testing.T) {
	old := defaultTouchOptimize
	defer func() { defaultTouchOptimize = old }()
	defaultTouchOptimize = func() bool { return true }
	if !(settings{}).touchOptimizeOn() {
		t.Fatal("nil setting should use the platform default (true)")
	}
	off := false
	if (settings{TouchOptimize: &off}).touchOptimizeOn() {
		t.Fatal("explicit false must turn touch optimization off")
	}
	defaultTouchOptimize = func() bool { return false }
	on := true
	if !(settings{TouchOptimize: &on}).touchOptimizeOn() {
		t.Fatal("explicit true must turn touch optimization on")
	}
	if (settings{}).touchOptimizeOn() {
		t.Fatal("nil setting should use the platform default (false)")
	}
}

func TestTouchFirstTapWakesHiddenHUDOnly(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	s := &slot{v: dy.Video{ID: "1", PlayURL: "https://example.com/v.mp4"}}
	p := &page{list: []*slot{s}, done: true}
	a := withRoots(&app{
		mode:          modeDouyin,
		touchOptimize: true,
		pages:         []*page{p},
		posted:        make(chan func(), 8),
		now:           func() time.Time { return now },
	})
	a.lastNav = now
	down := ui.InputEvent{Kind: ui.InputPointerDown, Button: 0, X: 100, Y: 100, Time: now, Pointer: ui.PointerTouch}
	up := ui.InputEvent{Kind: ui.InputPointerUp, Button: 0, X: 100, Y: 100, Time: now, Clicks: 1, Pointer: ui.PointerTouch}

	if !a.pictureInput(p, down) || !a.pictureInput(p, up) {
		t.Fatal("first touch tap was not handled")
	}
	if a.paused || a.pictureTap.pending {
		t.Fatalf("first touch tap paused: paused=%v pending=%v", a.paused, a.pictureTap.pending)
	}
	if a.stageHUD.activeAt.IsZero() {
		t.Fatal("first touch tap did not wake the stage HUD")
	}

	// The next tap, with the HUD now visible, is a normal play/pause tap.
	a.stageHUD.visible = true
	if !a.pictureInput(p, down) || !a.pictureInput(p, ui.InputEvent{Kind: ui.InputPointerUp, Button: 0, X: 100, Y: 100, Time: now.Add(100 * time.Millisecond), Clicks: 1, Pointer: ui.PointerTouch}) {
		t.Fatal("second touch tap was not handled")
	}
	if !a.pictureTap.pending {
		t.Fatal("second touch tap did not arm play/pause")
	}
}

func TestTouchTapWakesHUDAndDoesNotPause(t *testing.T) {
	a, tt := wheelFeedApp(t)
	a.mode = modeDouyin
	a.touchOptimize = true
	a.paused = false
	a.stageHUD.visible = false
	p := a.cur()
	now := tt.Now()
	down := ui.InputEvent{Kind: ui.InputPointerDown, X: 300, Y: 300, Pointer: ui.PointerTouch}
	up := ui.InputEvent{Kind: ui.InputPointerUp, X: 300, Y: 300, Pointer: ui.PointerTouch, Clicks: 1, Time: now}
	if !a.pictureInput(p, down) || !a.pictureInput(p, up) {
		t.Fatal("picture press not handled")
	}
	if a.paused {
		t.Fatal("first tap on hidden controls paused instead of waking them")
	}
	if a.stageHUD.activeAt.IsZero() {
		t.Fatal("first tap did not wake the stage HUD")
	}
}

func TestTouchVolumeTapOpensSliderWithoutMuting(t *testing.T) {
	a, tt := wheelFeedApp(t)
	a.mode = modeDouyin
	a.touchOptimize = true
	a.volume, a.muted = 0.8, false
	tt.Frame()
	tt.Frame()
	if err := tt.Click("静音"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.muted {
		t.Fatal("tapping the speaker muted instead of opening the volume slider")
	}
	if !a.volumeOpen {
		t.Fatal("tapping the speaker did not open the volume slider")
	}
}

func TestMouseVolumeClickStillMutes(t *testing.T) {
	a, tt := wheelFeedApp(t)
	a.mode = modeDouyin
	a.touchOptimize = false
	a.volume, a.muted = 0.8, false
	tt.Frame()
	tt.Frame()
	if err := tt.Click("静音"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.muted {
		t.Fatal("mouse click on the speaker should still mute")
	}
}

func TestTouchBrandMenuRevealsGroupedSwitchesWithoutHover(t *testing.T) {
	a, tt := allModesApp(t)
	a.mode = modeDouyin
	a.touchOptimize = true
	tt.Frame()
	if err := tt.Click("切换模式"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("抖音") || !tt.HasText("TikTok") {
		t.Fatalf("touch brand menu did not show both Douyin and TikTok tabs without hover: %q", tt.Texts())
	}
	if err := tt.Click("切换到 " + a.modeTitle(modeTikTok)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.mode != modeTikTok || a.brandMenuOpen {
		t.Fatalf("tapping TikTok in touch brand menu: mode=%v menuOpen=%v", a.mode, a.brandMenuOpen)
	}

	// The switcher is shared by every mode: from TikTok the grouped switches
	// stay visible too, so a touchscreen can still pick Douyin without hover.
	a.brandMenuOpen = true
	tt.Frame()
	if !tt.HasText("抖音") || !tt.HasText("TikTok") {
		t.Fatalf("brand menu in TikTok hid grouped switches: %q", tt.Texts())
	}
	if err := tt.Click("切换到 " + a.modeTitle(modeDouyin)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.mode != modeDouyin {
		t.Fatalf("tapping Douyin in touch brand menu: mode=%v", a.mode)
	}
}
