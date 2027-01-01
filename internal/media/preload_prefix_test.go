package media

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// A prefix preload asks for and keeps more than the usual 256 KiB head, so a
// prewarmed video opens on bytes already in RAM.
func TestPreflightCachesPrefixBytes(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), 192<<10) // 3 MiB
	var mu sync.Mutex
	var ranges []string
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ranges = append(ranges, r.Header.Get("Range"))
		mu.Unlock()
		http.ServeContent(w, r, "video.mp4", time.Unix(0, 0), bytes.NewReader(data))
	}))
	defer cdn.Close()

	proxy := &streamProxy{routes: make(map[string]*proxyRoute), client: cdn.Client()}
	const want = 1 << 20
	u, release, err := proxy.registerOptions(context.Background(), cdn.URL+"/video.mp4", StreamOptions{preloadHead: true, preloadBytes: want}, true)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	mu.Lock()
	first := ""
	if len(ranges) > 0 {
		first = ranges[0]
	}
	mu.Unlock()
	if first != fmt.Sprintf("bytes=0-%d", want-1) {
		t.Fatalf("preload Range = %q, want bytes=0-%d", first, want-1)
	}
	route := proxy.routeOf(u)
	if route == nil {
		t.Fatal("no route registered")
	}
	if len(route.headData) != want {
		t.Fatalf("cached head = %d bytes, want %d", len(route.headData), want)
	}
	if route.headTotal != int64(len(data)) {
		t.Fatalf("head total = %d, want %d", route.headTotal, len(data))
	}
	// The player's first range is served from the cached prefix, without
	// asking the CDN for those bytes again.
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	req.Header.Set("Range", "bytes=0-65535")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("proxy status = %d, want 206", resp.StatusCode)
	}
	mu.Lock()
	after := len(ranges)
	mu.Unlock()
	if after != 1 {
		t.Fatalf("preloaded prefix hit upstream again: ranges=%v", ranges)
	}
}

func TestPreflightHeadLimitCap(t *testing.T) {
	if got := preflightHeadLimit(StreamOptions{}); got != vodHeadCacheSize {
		t.Fatalf("default limit = %d, want %d", got, vodHeadCacheSize)
	}
	if got := preflightHeadLimit(StreamOptions{preloadBytes: 1 << 20}); got != 1<<20 {
		t.Fatalf("prefix limit = %d, want 1 MiB", got)
	}
	if got := preflightHeadLimit(StreamOptions{preloadBytes: 100 << 20}); got != maxPreloadBytes {
		t.Fatalf("capped limit = %d, want %d", got, maxPreloadBytes)
	}
}

// The helper wrapper used by the Douyin module must exist on this platform too.
func TestPreloadStreamPrefixWrapper(t *testing.T) {
	if w := PreloadStreamPrefix(context.Background(), "", StreamOptions{}, 1<<20); w != nil {
		t.Fatal("empty source returned a warm video")
	}
	if w := PreloadStreamPrefix(context.Background(), "", StreamOptions{}, 0); w != nil {
		t.Fatal("empty source returned a warm video")
	}
}
