package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"douyin/internal/dy"
	"github.com/egoist/mygo"
)

// Douyin preloads real prefixes for both the next video and the one after it,
// and only in the Douyin module.
func TestDouyinPreloadsNextAndNextNextPrefixes(t *testing.T) {
	t.Parallel()
	started := make(chan string, 4)
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		select {
		case started <- r.URL.Path:
		default:
		}
		<-r.Context().Done()
	}))
	defer cdn.Close()
	defer cdn.CloseClientConnections()

	cur := &slot{v: dy.Video{ID: "1", PlayURL: cdn.URL + "/v1.mp4"}}
	next := &slot{v: dy.Video{ID: "2", PlayURL: cdn.URL + "/v2.mp4"}}
	far := &slot{v: dy.Video{ID: "3", PlayURL: cdn.URL + "/v3.mp4"}}
	ready(t, cur)
	defer aRelease(t, cur)
	defer aRelease(t, next)
	defer aRelease(t, far)
	p := &page{list: []*slot{cur, next, far}, done: true}
	a := withRoots(&app{win: &mygo.Window{}, mode: modeDouyin, pages: []*page{p}, posted: make(chan func(), 8)})
	defer a.closePreloads()

	a.preloadNextVideo(p)
	if a.preload.slot != next || a.preload.asset == nil {
		t.Fatalf("next preload = %+v, want slot %p with asset", a.preload, next)
	}
	if a.preloadFar.slot != far || a.preloadFar.asset == nil {
		t.Fatalf("far preload = %+v, want slot %p with asset", a.preloadFar, far)
	}
	got := map[string]bool{}
	deadline := time.After(2 * time.Second)
	for len(got) < 2 {
		select {
		case path := <-started:
			got[path] = true
		case <-deadline:
			t.Fatalf("preload requests started = %v, want /v2.mp4 and /v3.mp4", got)
		}
	}

	// Moving one step forward promotes the far prefix instead of refetching it.
	a.preload = nextVideo{}
	p.idx = 1
	ready(t, next)
	asset := a.preloadFar.asset
	a.preloadNextVideo(p)
	if a.preload.asset != asset || a.preload.slot != far {
		t.Fatalf("promoted preload = %+v, want previous far asset on %p", a.preload, far)
	}
	if a.preloadFar.asset != nil || a.preloadFar.slot != nil {
		t.Fatalf("far preload after promotion at end of list = %+v, want empty", a.preloadFar)
	}

	// Switching away from Douyin drops every preload and keeps none.
	a.mode = modeTikTok
	a.preloadNextVideo(p)
	if a.preload.asset != nil || a.preloadFar.asset != nil {
		t.Fatalf("non-Douyin mode kept preloads: next=%+v far=%+v", a.preload, a.preloadFar)
	}
}

func aRelease(t *testing.T, s *slot) {
	t.Helper()
	if s.vp != nil {
		s.vp.Close()
	}
}
