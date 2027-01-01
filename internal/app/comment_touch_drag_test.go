package app

import (
	"fmt"
	"testing"
	"time"

	"douyin/internal/dy"
	"github.com/egoist/mygo/ui"
)

func TestTouchCommentListDragsFromText(t *testing.T) {
	sh := &sheet{done: true, tab: sheetTabComments, v: dy.Video{ID: "v"}}
	for i := range 30 {
		sh.items = append(sh.items, dy.Comment{ID: fmt.Sprint(i), Text: fmt.Sprintf("第%d条评论，这是一段用来测试触屏滑动的较长文字内容。", i)})
	}
	a := withRoots(&app{mode: modeDouyin, touchOptimize: true, pages: []*page{stub("推荐", 1)}, posted: make(chan func(), 8)})
	tt := ui.NewTester(func(c *ui.Context) { a.commentPanel(c, sh, 360) }, 420, 760)
	tt.Frame()
	r, ok := tt.Find("第0条评论，这是一段用来测试触屏滑动的较长文字内容。")
	if !ok {
		r, ok = tt.Find("第0条评论")
	}
	if !ok {
		t.Fatalf("comment text not found: %q", tt.Texts())
	}
	y := r.Y + r.H/2
	for _, x := range []float32{10, 30, r.X + 4, r.X + r.W/2, r.X + r.W - 4, 340} {
		first, _ := sh.list.Visible()
		tt.Advance(time.Second)
		tt.Press(x, y)
		tt.Advance(16 * time.Millisecond)
		tt.Move(x, y-30)
		tt.Advance(16 * time.Millisecond)
		tt.Move(x, y-200)
		tt.Frame()
		tt.Release(x, y-200)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		after, _ := sh.list.Visible()
		t.Logf("drag x=%v -> first row %d -> %d", x, first, after)
	}
}

// TestTouchCommentListDragsInFullLayout drags a comment's text through the
// app's real root (which handles wheel/observe input and tracks the pointer):
// the comment list must scroll.
func TestTouchCommentListDragsInFullLayout(t *testing.T) {
	sh := &sheet{done: true, v: dy.Video{ID: "v", PlayURL: "https://example.com/v.mp4"}}
	for i := range 30 {
		sh.items = append(sh.items, dy.Comment{ID: fmt.Sprint(i), Author: fmt.Sprintf("用户%d", i), AuthorID: fmt.Sprint("u", i), Text: fmt.Sprintf("第%d条实景评论，这是一段用来测试触屏滑动的较长文字内容。", i)})
	}
	a, tt := findTestApp(t, sh)
	a.touchOptimize = true
	tt.Frame()
	a.comments(a.cur().list[0])
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	r, ok := tt.Find("第0条实景评论，这是一段用来测试触屏滑动的较长文字内容。")
	if !ok {
		t.Fatalf("comment text not found: %q", tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	before, _ := sh.list.Visible()
	tt.Press(x, y)
	tt.Advance(16 * time.Millisecond)
	tt.Move(x, y-30)
	tt.Advance(16 * time.Millisecond)
	tt.Move(x, y-200)
	tt.Frame()
	tt.Release(x, y-200)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	after, _ := sh.list.Visible()
	if after <= before {
		t.Fatalf("drag on comment text in full layout did not scroll: first row %d -> %d", before, after)
	}
}
