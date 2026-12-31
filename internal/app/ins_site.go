package app

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The Instagram website inside MyDouyin: the real instagram.com pages in an
// embedded WebView, for what the native MyIns screens do not have — private
// messages and the rest of the web app. It shares the plugin's overseas
// session (where the web sign-in keeps its cookies) and frees the page when
// closed.
const (
	instagramWebHome     = "https://www.instagram.com/"
	instagramWebMessages = "https://www.instagram.com/direct/inbox/"
)

type insSite struct {
	a      *app
	v      *mygo.WebView
	open   bool
	at     string // the entry that opened it: "messages" or "web"
	title  string
	zoom   float64
	resume func()
}

func isInstagramPlugin(p *pluginApp) bool {
	return p != nil && p.id == "ins"
}

// openInsSite shows u in the in-app Instagram website overlay, opening at
// entry ("messages" or "web") under title. The WebView is created on first
// use and reuses the session the plugin's own web sign-in used, so an
// Instagram account already signed in to MyIns is signed in here too.
func (a *app) openInsSite(p *pluginApp, u, entry, title string) {
	if u == "" || !isInstagramPlugin(p) {
		return
	}
	if a.activePlugin() != p || a.win == nil {
		// No window (a test's view) or the user already left MyIns.
		return
	}
	s := &a.insSite
	if s.v == nil {
		opts, err := a.hostApp().overseas.pageOptions()
		if err != nil {
			a.toast = "Instagram 网页版打不开：" + err.Error()
			return
		}
		if opts.Session == nil && p.webSign.session != nil {
			opts.Session = p.webSign.session
		}
		if runtime.GOOS == "darwin" {
			opts.UserAgentSuffix = safariUA
		}
		opts = pluginUserAgentPageOptions(opts, p.manifest.Network.UserAgent)
		if opts.PreloadScript != "" {
			opts.PreloadScript = ttSiteTouchScript + "\n" + opts.PreloadScript
		} else {
			opts.PreloadScript = ttSiteTouchScript
		}
		v, err := newWebView(a.win, mygo.WebViewOptions{URL: u, Page: opts})
		if err != nil {
			if !a.handleMissingWebView2(err, "打开 Instagram 网页版", func() { a.openInsSiteSoon(p, u, entry, title) }) {
				a.toast = "Instagram 网页版打不开：" + err.Error()
			}
			return
		}
		v.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
			if !allowPluginWebSignPopupForManifest(p.manifest, req.URL, "instagram.com") {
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
				Title:  tl("Instagram"),
				Width:  pw,
				Height: ph,
				Page:   opts,
			}
		})
		s.v = v
	} else if cur := s.v.Page().URL(); cur != u {
		if err := s.v.Page().LoadURL(u); err != nil {
			a.toast = "Instagram 网页版打不开：" + err.Error()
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

// openInsSiteSoon opens the overlay on the next frame, so a click handler
// never creates the WebView while the current frame is still being laid out.
func (a *app) openInsSiteSoon(p *pluginApp, u, entry, title string) {
	if a.win == nil {
		a.openInsSite(p, u, entry, title)
		return
	}
	a.post(func() {
		if !a.quitting {
			a.openInsSite(p, u, entry, title)
		}
	})
}

// closeInsSite hides the overlay, frees its WebView and resumes what played
// before it.
func (a *app) closeInsSite() {
	a.shutInsSite(true)
}

// shutInsSite is closeInsSite for callers that must not resume playback
// (switching modes, changing the proxy).
func (a *app) shutInsSite(resume bool) {
	s := &a.insSite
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
}

// destroy frees the WebView as the app shuts down.
func (s *insSite) destroy() {
	s.open = false
	if s.v != nil {
		s.v.Destroy()
		s.v = nil
	}
}

// instagramSiteZoom steps the overlay page's zoom by delta (in 10% steps).
func (a *app) instagramSiteZoom(delta float64) {
	s := &a.insSite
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

// insSiteOverlay draws the full-window Instagram website beneath the top bar:
// a small browser bar (back / forward / reload / zoom / close) over the page.
func (a *app) insSiteOverlay(c *ui.Context) {
	s := &a.insSite
	if !s.open || s.v == nil {
		return
	}
	p := s.v.Page()
	v := s.v
	title := s.title
	if title == "" {
		title = "Instagram 网页版"
	}
	ui.Column(c.Key("ins-site-overlay")).Absolute().Top(topBarHeight).Left(0).Right(0).Bottom(0).
		Background(pal.popover).ZIndex(41).Children(func() {
		ui.Row(c.Key("ins-site-bar")).Height(44).PaddingX(12).Gap(6).AlignItems(ui.Center).
			Background(pal.raised).Children(func() {
			if ui.Button(c.Key("ins-site-back"), tl("后退")).Disabled(!p.CanGoBack()).Clicked() {
				p.GoBack()
			}
			if ui.Button(c.Key("ins-site-forward"), tl("前进")).Disabled(!p.CanGoForward()).Clicked() {
				p.GoForward()
			}
			if ui.Button(c.Key("ins-site-reload"), tl("刷新")).Clicked() {
				p.Reload()
			}
			ui.Text(c, tl(title)).FontSize(13.5).FontWeight(boldWeight(600)).TextColor(pal.strong).Grow(1).SingleLine()
			if ui.Button(c.Key("ins-site-zoom-out"), tl("缩小")).Clicked() {
				a.instagramSiteZoom(-0.1)
			}
			if ui.Button(c.Key("ins-site-zoom-in"), tl("放大")).Clicked() {
				a.instagramSiteZoom(0.1)
			}
			if ui.Button(c.Key("ins-site-close"), tl("关闭")).Clicked() {
				// Tear down on the next frame so this frame still renders the view it owns.
				a.post(func() { a.closeInsSite() })
			}
		})
		ui.WebView(c.Key("ins-site-web"), v).Grow(1)
	})
}
