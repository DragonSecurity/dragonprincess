package theme

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

// "-" is not a valid theme name, so these never shadow a theme's assets.
const (
	liveScript = AssetPrefix + "-/live.js"
	liveEvents = AssetPrefix + "-/events"
	livePoll   = 300 * time.Millisecond
)

// An external script, so development runs under the same script-src 'self'
// policy as production.
const liveJS = `const seen = document.currentScript.dataset.version;
new EventSource("` + liveEvents + `").onmessage = (e) => {
  if (e.data !== seen) location.reload();
};
`

var liveTmpl = template.Must(template.New("live").Parse(
	`<script src="{{.Src}}" data-version="{{.Version}}" defer></script>`))

// Live reports whether the theme is being edited on disk.
func (t *Theme) Live() bool { return t.opts.Live }

// LiveTag is the script that reloads a page when the theme changes, or
// nothing in production. It carries the version the page was rendered from,
// so an edit made before the stream connects is still noticed.
func (t *Theme) LiveTag() template.HTML {
	if !t.opts.Live {
		return ""
	}
	var b strings.Builder
	_ = liveTmpl.Execute(&b, struct{ Src, Version string }{liveScript, t.fingerprint()})
	return template.HTML(b.String())
}

// fingerprint changes when any file in the theme is added, removed or saved.
func (t *Theme) fingerprint() string {
	h := sha256.New()
	_ = fs.WalkDir(t.fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // a file can vanish mid-save; the next poll sees the result
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintln(h, p, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func (t *Theme) serveLive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == liveScript {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, liveJS)
		return
	}
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{}) // outlive the server's WriteTimeout
	w.Header().Set("Content-Type", "text/event-stream")
	tick := time.NewTicker(livePoll)
	defer tick.Stop()
	for last := ""; ; {
		if v := t.fingerprint(); v != last {
			last = v
			fmt.Fprintf(w, "data: %s\n\n", v)
			if rc.Flush() != nil {
				return
			}
		}
		select {
		case <-tick.C:
		case <-r.Context().Done():
			return
		case <-t.opts.Done:
			return
		}
	}
}
