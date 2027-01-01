package app

import "testing"

// TestSwipeMostlySideways checks that a swipe counts as sideways only when
// it clearly moved farther across than along: a mostly vertical swipe with
// a slight slant stays vertical.
func TestSwipeMostlySideways(t *testing.T) {
	cases := []struct {
		dx, dy float32
		want   bool
	}{
		{10, 30, false},
		{30, 30, false},
		{40, 30, false}, // only slightly more across
		{61, 30, true},  // clearly sideways
		{-61, 30, true},
		{10, -30, false},
		{0, 0, false},
		{90, 0, true},
	}
	for _, tc := range cases {
		if got := swipeMostlySideways(tc.dx, tc.dy); got != tc.want {
			t.Errorf("swipeMostlySideways(%v, %v) = %v, want %v", tc.dx, tc.dy, got, tc.want)
		}
	}
}
