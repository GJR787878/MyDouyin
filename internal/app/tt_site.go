package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"douyin/internal/tiktok"
)

// The TikTok website inside MyDouyin: the real tiktok.com pages in an
// embedded WebView, for what the native MyTikTok surface does not have —
// private messages, notifications, uploads and the rest of the web app.
// It has a WebView of its own, sharing the overseas session's proxy and
// TikTok cookies with the API client, and frees its page when closed.
const (
	tiktokWebHome     = "https://www.tiktok.com/foryou"
	tiktokWebMessages = "https://www.tiktok.com/messages"
)

type ttSite struct {
	a      *app
	v      *mygo.WebView
	open   bool
	at     string // the entry that opened it: "messages" or "web"
	title  string
	zoom   float64
	resume func()
}

// ttSiteTouchScript turns a mouse drag (what this port's touchscreen sends)
// into scrolling for the page under the pointer: WKWebView does not scroll
// on a mouse drag, so without it the website cannot be swiped by finger.
// A press that moves less than the slop stays a click.
const ttSiteTouchScript = `
(function () {
  if (window.__ttSitePan) return;
  window.__ttSitePan = true;
  var dragging = false, moved = false, sx = 0, sy = 0, lx = 0, ly = 0;
  var scroller = null, suppress = false, suppressTimer = 0, SLOP = 8;

  function scrollable(el) {
    while (el && el.nodeType === 1 && el !== document.body && el !== document.documentElement) {
      var st = null;
      try { st = window.getComputedStyle(el); } catch (e) {}
      if (st && /(auto|scroll|overlay)/.test(st.overflowY) && el.scrollHeight > el.clientHeight + 2) return el;
      el = el.parentElement;
    }
    return null;
  }
  function nextScrollable(el) {
    el = el && el.parentElement;
    return scrollable(el);
  }
  function editable(el) {
    while (el && el.nodeType === 1) {
      var tag = (el.tagName || "").toLowerCase();
      if (tag === "input" || tag === "textarea" || tag === "select" || el.isContentEditable) return true;
      el = el.parentElement;
    }
    return false;
  }
  function pan(dy) {
    var left = dy, el = scroller;
    while (el && left !== 0) {
      var before = el.scrollTop;
      el.scrollTop = before - left;
      left -= before - el.scrollTop;
      if (left === 0) return;
      el = nextScrollable(el);
    }
    if (left !== 0) window.scrollBy(0, -left);
  }
  function onDown(e) {
    if (e.button !== 0 || e.ctrlKey || e.metaKey) return;
    if (editable(e.target)) return;
    dragging = true; moved = false; suppress = false;
    sx = lx = e.clientX; sy = ly = e.clientY;
    scroller = scrollable(e.target);
  }
  function onMove(e) {
    if (!dragging) return;
    if (!moved) {
      var dx = Math.abs(e.clientX - sx), dy = Math.abs(e.clientY - sy);
      if (dx < SLOP && dy < SLOP) return;
      if (dy < SLOP && dx >= SLOP) { dragging = false; return; }
      moved = true;
      document.documentElement.style.setProperty("user-select", "none", "important");
      try { window.getSelection().removeAllRanges(); } catch (err) {}
    }
    var step = e.clientY - ly;
    lx = e.clientX; ly = e.clientY;
    if (step !== 0) pan(step);
    e.preventDefault();
  }
  function finish() {
    if (!dragging) return;
    dragging = false;
    if (moved) {
      suppress = true;
      clearTimeout(suppressTimer);
      suppressTimer = setTimeout(function () { suppress = false; }, 80);
      document.documentElement.style.removeProperty("user-select");
    }
    moved = false;
  }
  window.addEventListener("mousedown", onDown, true);
  window.addEventListener("mousemove", onMove, true);
  window.addEventListener("mouseup", finish, true);
  window.addEventListener("blur", finish, true);
  window.addEventListener("dragstart", function (e) { if (dragging) e.preventDefault(); }, true);
  window.addEventListener("selectstart", function (e) { if (dragging && moved) e.preventDefault(); }, true);
  window.addEventListener("click", function (e) {
    if (!suppress) return;
    suppress = false;
    e.preventDefault(); e.stopPropagation(); e.stopImmediatePropagation();
  }, true);
})();
`

// openTikTokSite shows u in the in-app TikTok website overlay, opening at
// entry ("messages" or "web") under title. The WebView is created on first
// use and shares the overseas proxy session and TikTok cookies with ttWeb
// and the API client; the page keeps its state while the overlay is shown,
// and closing frees it.
func (a *app) openTikTokSite(u, entry, title string) {
	if u == "" {
		return
	}
	if a.win == nil {
		// No window (a test's view): nothing to put a WebView in.
		return
	}
	if a.ensureTikTokClient() == nil {
		return
	}
	s := &a.ttSite
	if a.ttWeb.layout {
		a.ttWeb.layout, a.ttWeb.login, a.ttWeb.importOpen, a.ttWeb.title = false, false, false, ""
	}
	if s.v == nil {
		opts, err := a.hostApp().overseas.pageOptions()
		if err != nil {
			a.toast = "TikTok 网页版打不开：" + err.Error()
			return
		}
		if opts.PreloadScript != "" {
			opts.PreloadScript = ttSiteTouchScript + "\n" + opts.PreloadScript
		} else {
			opts.PreloadScript = ttSiteTouchScript
		}
		v, err := newWebView(a.win, mygo.WebViewOptions{URL: u, Page: opts})
		if err != nil {
			if !a.handleMissingWebView2(err, "打开 TikTok 网页版", func() { a.openTikTokSiteSoon(u, entry, title) }) {
				a.toast = "TikTok 网页版打不开：" + err.Error()
			}
			return
		}
		v.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
			if !allowTikTokPopup(req.URL) {
				return nil
			}
			pw, ph := req.Width, req.Height
			if pw < 360 || pw > 1200 {
				pw = 520
			}
			if ph < 420 || ph > 1000 {
				ph = 680
			}
			return &mygo.WindowOptions{
				Title:  tl("TikTok"),
				Width:  pw,
				Height: ph,
				Page:   opts,
			}
		})
		s.v = v
	} else if cur := s.v.Page().URL(); cur != u {
		if err := s.v.Page().LoadURL(u); err != nil {
			a.toast = "TikTok 网页版打不开：" + err.Error()
			return
		}
	}
	if !s.open {
		s.resume = a.pausePlayback()
	}
	s.open, s.at, s.title = true, entry, title
	if s.zoom <= 0 {
		s.zoom = 1
	}
	s.v.Page().SetZoomFactor(s.zoom)
}

// openTikTokSiteSoon opens the overlay on the next frame, so a click handler
// never creates the WebView while the current frame is still being laid out.
func (a *app) openTikTokSiteSoon(u, entry, title string) {
	if a.win == nil {
		a.openTikTokSite(u, entry, title)
		return
	}
	a.post(func() {
		if !a.quitting {
			a.openTikTokSite(u, entry, title)
		}
	})
}

// closeTikTokSite hides the overlay, frees its WebView, resumes what played
// before it, and takes any TikTok login made in it back to the API client.
func (a *app) closeTikTokSite() {
	a.shutTikTokSite(true)
}

// shutTikTokSite is closeTikTokSite for callers that must not resume
// playback (switching modes, changing the proxy, opening another overlay).
func (a *app) shutTikTokSite(resume bool) {
	s := &a.ttSite
	if !s.open && s.v == nil {
		return
	}
	s.open = false
	if s.v != nil {
		s.v.Destroy()
		s.v = nil
	}
	if resume && s.resume != nil {
		s.resume()
	}
	s.resume = nil
	a.syncTikTokWebCookies()
}

// destroy frees the WebView as the app shuts down.
func (s *ttSite) destroy() {
	s.open = false
	if s.v != nil {
		s.v.Destroy()
		s.v = nil
	}
}

// syncTikTokWebCookies copies the TikTok cookies of the overseas WebView
// session (where the overlay's page logs in) back to the API client, so a
// login or logout made in the website shows in the native MyTikTok pages.
func (a *app) syncTikTokWebCookies() {
	tt := a.tt
	if tt == nil {
		return
	}
	go func() {
		s, err := a.overseasCookieSession()
		if err != nil {
			return
		}
		list, err := overseasCookies(s, "tiktok.com")
		if err != nil || len(list) == 0 {
			return
		}
		cs := dyCookies(list)
		if !tiktok.LoggedIn(cs) {
			return
		}
		was := tt.HasSession()
		if err := tt.SaveCookies(cs); err != nil {
			log.Printf("tiktok: save website cookies: %v", err)
			return
		}
		if was {
			return
		}
		a.post(func() {
			if a.isTikTok() {
				a.signedIn = true
				if a.ttFeed != nil {
					a.refresh(a.ttFeed)
				}
			} else if a.ttSnap != nil {
				a.ttSnap.signedIn = true
			}
			a.loadTikTokAccount()
		})
	}()
}

// tiktokSiteZoom steps the overlay page's zoom by delta (in 10% steps).
func (a *app) tiktokSiteZoom(delta float64) {
	s := &a.ttSite
	if s.v == nil {
		return
	}
	z := s.zoom
	if z <= 0 {
		z = 1
	}
	z = float64(int((z+delta)*10+0.5)) / 10
	if z < 0.5 {
		z = 0.5
	}
	if z > 2 {
		z = 2
	}
	s.zoom = z
	s.v.Page().SetZoomFactor(z)
}

// ttSiteOverlay draws the full-window TikTok website beneath the top bar:
// a small browser bar (back / forward / reload / zoom / close) over the page.
func (a *app) ttSiteOverlay(c *ui.Context) {
	s := &a.ttSite
	if !s.open || s.v == nil {
		return
	}
	p := s.v.Page()
	v := s.v
	title := s.title
	if title == "" {
		title = "TikTok 网页版"
	}
	ui.Column(c.Key("tt-site-overlay")).Absolute().Top(topBarHeight).Left(0).Right(0).Bottom(0).
		Background(pal.popover).ZIndex(41).Children(func() {
		ui.Row(c.Key("tt-site-bar")).Height(44).PaddingX(12).Gap(6).AlignItems(ui.Center).
			Background(pal.raised).Children(func() {
			if ui.Button(c.Key("tt-site-back"), tl("后退")).Disabled(!p.CanGoBack()).Clicked() {
				p.GoBack()
			}
			if ui.Button(c.Key("tt-site-forward"), tl("前进")).Disabled(!p.CanGoForward()).Clicked() {
				p.GoForward()
			}
			if ui.Button(c.Key("tt-site-reload"), tl("刷新")).Clicked() {
				p.Reload()
			}
			ui.Text(c, tl(title)).FontSize(13.5).FontWeight(boldWeight(600)).TextColor(pal.strong).Grow(1).SingleLine()
			if ui.Button(c.Key("tt-site-zoom-out"), tl("缩小")).Clicked() {
				a.tiktokSiteZoom(-0.1)
			}
			if ui.Button(c.Key("tt-site-zoom-in"), tl("放大")).Clicked() {
				a.tiktokSiteZoom(0.1)
			}
			if ui.Button(c.Key("tt-site-close"), tl("关闭")).Clicked() {
				// Tear down on the next frame so this frame still renders the view it owns.
				a.post(func() { a.closeTikTokSite() })
			}
		})
		ui.WebView(c.Key("tt-site-web"), v).Grow(1)
	})
}
