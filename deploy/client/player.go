package main

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
)

//go:embed play/tailtomy.png play/tailtomy-192.png play/index.html play/app.js play/style.css play/sw.js play/manifest.webmanifest play/sample.json play/sample.en.json
var playFiles embed.FS

type pack struct {
	Profile  *profile         `json:"profile,omitempty"`
	Schema   int              `json:"schema"`
	ID       string           `json:"id"`
	Title    string           `json:"title"`
	Revision int              `json:"revision"`
	Items    []map[string]any `json:"items"`
}
type source struct {
	Pack     pack   `json:"pack"`
	Previous *pack  `json:"previous,omitempty"`
	URL      string `json:"url,omitempty"`
	Auto     bool   `json:"auto"`
	Checked  string `json:"checked,omitempty"`
	Message  string `json:"message,omitempty"`
}
type library struct {
	// Empty ID denotes the standard layout. A saved empty list hides all optional tabs.
	Footers  map[string][]string `json:"footers,omitempty"`
	Override *region             `json:"monitorOverride,omitempty"`
	ActiveID string              `json:"activeId,omitempty"`
	Active   *profile            `json:"active,omitempty"`
	Schema   int                 `json:"schema"`
	Rev      int64               `json:"rev"`
	Personal json.RawMessage     `json:"personal"`
	Sources  []source            `json:"sources"`
}
type request struct {
	Footer   []string        `json:"footer"`
	Region   *region         `json:"region,omitempty"`
	Text     string          `json:"text"`
	Op       string          `json:"op"`
	Rev      int64           `json:"rev"`
	ID       string          `json:"id"`
	URL      string          `json:"url"`
	Auto     bool            `json:"auto"`
	Pack     pack            `json:"pack"`
	Personal json.RawMessage `json:"personal"`
	Backup   library         `json:"backup"`
}
type player struct {
	screen          string
	offline         bool
	width, height   int
	fixedResolution bool
	monitor         monitor
	captureConfig   func(int, region) error
	db              *sql.DB
	mu              sync.Mutex
	ctx             context.Context
	cancel          context.CancelFunc
	fetch           func(context.Context, string) (pack, error)
	navigate        func(context.Context, string) error
	location        func(context.Context) (string, error)
	currentURL      func(context.Context) (string, error)
	history         func(context.Context, string) error
}

const maxLibrary = 6 << 20

var jst = time.FixedZone("JST", 9*3600)
var idRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,79}$`)
var feedRE = regexp.MustCompile(`^https://raw\.githubusercontent\.com/[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+/[a-zA-Z0-9_./-]+\.(json|yaml|yml)$`)

func validFeed(s string) bool {
	return len(s) < 512 && feedRE.MatchString(s) && !strings.Contains(s, "/../")
}
func validPack(p pack) bool {
	if p.Schema != 1 || !idRE.MatchString(p.ID) || p.Revision < 1 || p.Revision > 999999999 || strings.TrimSpace(p.Title) == "" || len(p.Title) > 240 || !p.Profile.valid() || (len(p.Items) < 1 && p.Profile == nil) || len(p.Items) > 500 {
		return false
	}
	pages := make(map[string]string)
	if p.Profile != nil {
		for _, page := range p.Profile.Pages {
			pages[page.ID] = page.Kind
		}
	}
	seen := map[string]bool{}
	for _, m := range p.Items {
		id, _ := m["id"].(string)
		title, _ := m["title"].(string)
		kind, _ := m["kind"].(string)
		if !idRE.MatchString(id) || seen[id] || strings.TrimSpace(title) == "" || len(title) > 360 {
			return false
		}
		seen[id] = true
		switch kind {
		case "task", "growth", "exchange", "event", "bookmark", "material":
		default:
			return false
		}
		for k, v := range m {
			switch k {
			case "pageId":
				id, ok := v.(string)
				if !ok || pages[id] != kind {
					return false
				}
			case "id", "title", "kind", "category", "note", "stage", "goal", "url", "start", "end", "deadline", "needs", "priority", "cycle", "days", "link":
				s, ok := v.(string)
				if !ok || len(s) > 4096 {
					return false
				}
				if k == "cycle" && s != "" && s != "day" && s != "week" && s != "month" && s != "once" && s != "days" {
					return false
				}
				if k == "url" && s != "" && !webAddress(s) {
					return false
				}
				if k == "start" || k == "end" || k == "deadline" {
					if s != "" {
						if _, e := time.Parse("2006-01-02", s); e != nil {
							return false
						}
					}
				}
			case "target":
				n, ok := v.(float64)
				if !ok || n < 1 || n > 999999 || n != float64(int(n)) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}
func decodeJSON(b []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("invalid JSON")
	}
	return nil
}
func fetchPack(ctx context.Context, address string) (pack, error) {
	var p pack
	failed := errors.New("取得できません。公開URLとJSON / YAML形式を確認してください。")
	if !validFeed(address) {
		return p, failed
	}
	// Connect only to a resolved public IPv4 address of the single allowed host.
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != "raw.githubusercontent.com:443" {
			return nil, failed
		}
		ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip4", "raw.githubusercontent.com")
		if e != nil {
			return nil, failed
		}
		for _, ip := range ips {
			ip = ip.Unmap()
			if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || netip.MustParsePrefix("198.18.0.0/15").Contains(ip) || ip.As4()[0] == 0 || ip.As4()[0] >= 224 {
				continue
			}
			c, e := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, "tcp4", net.JoinHostPort(ip.String(), "443"))
			if e == nil {
				return c, nil
			}
		}
		return nil, failed
	}}
	client := http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
	if e != nil {
		return p, failed
	}
	res, e := client.Do(req)
	if e != nil {
		return p, failed
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 524289))
	if res.StatusCode != 200 || e != nil || len(b) > 524288 {
		return pack{}, failed
	}
	return parsePack(b)
}
func openPlayer(dir string) (*player, error) {
	if dir == "" || dir == "." {
		return nil, errors.New("no app data")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, e := sql.Open("sqlite3", filepath.Join(dir, "player.sqlite"))
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	if _, e = db.Exec("CREATE TABLE IF NOT EXISTS library(id INTEGER PRIMARY KEY, data TEXT NOT NULL)"); e != nil {
		db.Close()
		return nil, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &player{db: db, ctx: ctx, cancel: cancel, fetch: fetchPack}
	if e = p.initMonitor(); e != nil {
		p.close()
		return nil, e
	}
	if _, e = p.load(); e != nil {
		p.close()
		return nil, e
	}
	return p, nil
}
func (p *player) close() { p.cancel(); p.db.Close() }
func (p *player) load() (library, error) {
	var l library
	var b string
	e := p.db.QueryRow("SELECT data FROM library WHERE id=1").Scan(&b)
	if e == sql.ErrNoRows {
		return library{Schema: 1, Personal: json.RawMessage(`{"items":{},"patch":{},"counts":{},"hide":{}}`), Sources: []source{}}, nil
	}
	if e != nil {
		return l, e
	}
	if len(b) > maxLibrary || decodeJSON([]byte(b), &l) != nil || !validLibrary(l) {
		return library{}, errors.New("保存データの形式を確認してください。")
	}
	return l, nil
}
func (p *player) save(l *library) error {
	l.Rev++
	b, e := json.Marshal(l)
	if e != nil || len(b) > maxLibrary {
		return errors.New("容量上限です。バックアップ後に不要な項目を整理してください。")
	}
	_, e = p.db.Exec("INSERT OR REPLACE INTO library(id,data) VALUES(1,?)", string(b))
	if e != nil {
		return errors.New("PCに保存できませんでした。")
	}
	return nil
}
func compatible(a, b pack) bool {
	kinds := map[string]any{}
	for _, m := range a.Items {
		kinds[m["id"].(string)] = m["kind"]
	}
	for _, m := range b.Items {
		if old := kinds[m["id"].(string)]; old != nil && old != m["kind"] {
			return false
		}
	}
	return true
}
func index(l library, id string) int {
	for i, s := range l.Sources {
		if s.Pack.ID == id {
			return i
		}
	}
	return -1
}
func applyPack(s *source, next pack) error {
	if next.ID != s.Pack.ID || !compatible(s.Pack, next) {
		return errors.New("テンプレートIDまたは項目の種類が一致しません。")
	}
	if next.Revision <= s.Pack.Revision {
		return errors.New("現在より大きい版番号が必要です。")
	}
	old := s.Pack
	s.Previous = &old
	s.Pack = next
	s.Message = "更新しました"
	return nil
}
func (p *player) refresh(id string, auto bool) error {
	l, e := p.load()
	if e != nil {
		return e
	}
	i := index(l, id)
	if i < 0 || !validFeed(l.Sources[i].URL) {
		return errors.New("購読先がありません。")
	}
	address := l.Sources[i].URL
	pack, err := p.fetch(p.ctx, address)
	p.mu.Lock()
	defer p.mu.Unlock()
	l, e = p.load()
	if e != nil {
		return e
	}
	i = index(l, id)
	if i < 0 || l.Sources[i].URL != address || auto && !l.Sources[i].Auto {
		return nil
	}
	s := &l.Sources[i]
	s.Checked = time.Now().In(jst).Format("2006/01/02 15:04")
	switch {
	case err != nil:
		s.Message = "取得失敗・現行版を維持"
	case pack.ID == id && pack.Revision == s.Pack.Revision:
		s.Message = "最新版です"
	case !sameDestinations(s.Pack, pack):
		s.Message = "接続先・表示の変更あり。URLから内容を確認して取り込んでください。"
	default:
		if err = applyPack(s, pack); err != nil {
			s.Message = err.Error()
		}
	}
	return p.save(&l)
}
func nextUpdate(t time.Time) time.Time {
	now := t.In(jst)
	next := time.Date(now.Year(), now.Month(), now.Day(), 8, 50, 0, 0, jst)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
func (p *player) schedule() {
	for {
		if l, e := p.load(); e == nil {
			for _, s := range l.Sources {
				if p.ctx.Err() != nil {
					return
				}
				if s.Auto && s.URL != "" {
					p.refresh(s.Pack.ID, true)
				}
			}
		}
		timer := time.NewTimer(time.Until(nextUpdate(time.Now())))
		select {
		case <-timer.C:
		case <-p.ctx.Done():
			timer.Stop()
			return
		}
	}
}

// Reject incomplete backups and future formats before replacing existing data.
func validLibrary(l library) bool {
	if (l.Override != nil && !l.Override.valid()) || !l.Active.valid() || l.Schema != 1 || l.Rev < 0 || !validPersonal(l.Personal) || l.Sources == nil || len(l.Sources) > 32 {
		return false
	}
	seen := map[string]bool{}
	for _, s := range l.Sources {
		if !validPack(s.Pack) || seen[s.Pack.ID] ||
			s.Previous != nil && (!validPack(*s.Previous) || s.Previous.ID != s.Pack.ID) ||
			s.URL != "" && !validFeed(s.URL) {
			return false
		}
		seen[s.Pack.ID] = true
	}
	for id, ids := range l.Footers {
		// An imported update can differ from the layout still in use.
		if (id != "" && !seen[id]) || ids == nil || len(ids) > 3 || !allowedKeys(ids, ids) {
			return false
		}
		for _, key := range ids {
			if !idRE.MatchString(key) {
				return false
			}
		}
	}
	return true
}

func validPersonal(b []byte) bool {
	var m map[string]map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil || len(m) != 4 {
		return false
	}
	for _, k := range []string{"items", "counts", "patch", "hide"} {
		if m[k] == nil {
			return false
		}
		for id, raw := range m[k] {
			if len(id) > 240 || strings.Contains(id, "__proto__") || id == "constructor" || id == "prototype" {
				return false
			}
			switch k {
			case "counts":
				var n int
				if json.Unmarshal(raw, &n) != nil || n < 0 || n > 999999 {
					return false
				}
			case "hide":
				var flag bool
				if json.Unmarshal(raw, &flag) != nil {
					return false
				}
			default:
				var item map[string]any
				if json.Unmarshal(raw, &item) != nil || item == nil {
					return false
				}
				for key, v := range item {
					switch key {
					case "pageId", "pageOwner":
						if id, ok := v.(string); !ok || !idRE.MatchString(id) {
							return false
						}
					case "id", "title", "kind", "category", "note", "stage", "goal", "url", "start", "end", "deadline", "needs", "priority", "cycle", "days", "link", "status":
						if _, ok := v.(string); !ok {
							return false
						}
					case "target", "owned":
						if n, ok := v.(float64); !ok || n < 0 || n > 999999 || n != float64(int(n)) {
							return false
						}
					default:
						return false
					}
				}
			}
		}
	}
	return true
}
func (p *player) change(r request) (library, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	l, e := p.load()
	if e != nil {
		return l, errors.New("保存データを読めません。")
	}
	if l.Rev != r.Rev {
		return l, errors.New("別の画面か自動更新で変更されました。再読み込みしてください。")
	}
	bad := errors.New("内容または形式を確認してください。")
	removedActive := r.Op == "remove" && l.ActiveID == r.ID
	i := index(l, r.ID)
	switch r.Op {
	case "region":
		if r.Region != nil && !r.Region.valid() {
			return l, bad
		}
		l.Override = r.Region
	case "activate":
		l.ActiveID = r.ID
		if r.ID == "" {
			l.Active = nil
		} else {
			if i < 0 || l.Sources[i].Pack.Profile == nil {
				return l, bad
			}
			l.Active = l.Sources[i].Pack.Profile
		}
		if ids, ok := l.Footers[r.ID]; ok {
			visible := l.Active.visibleIDs()
			l.Footers[r.ID] = slices.DeleteFunc(ids, func(id string) bool { return !slices.Contains(visible, id) })
		}
	case "footer":
		if r.Footer == nil {
			delete(l.Footers, l.ActiveID)
		} else {
			if len(r.Footer) > 3 || !allowedKeys(r.Footer, l.Active.visibleIDs()) {
				return l, bad
			}
			if l.Footers == nil {
				l.Footers = make(map[string][]string)
			}
			l.Footers[l.ActiveID] = r.Footer
		}
	case "write":
		if !validPersonal(r.Personal) {
			return l, bad
		}
		l.Personal = r.Personal
	case "import":
		if !validPack(r.Pack) || r.URL != "" && !validFeed(r.URL) {
			return l, bad
		}
		i = index(l, r.Pack.ID)
		if i < 0 {
			if len(l.Sources) >= 32 {
				return l, errors.New("テンプレートは32件までです。")
			}
			l.Sources = append(l.Sources, source{Pack: r.Pack, URL: r.URL, Auto: r.Auto && r.URL != ""})
		} else {
			s := &l.Sources[i]
			if s.URL != r.URL {
				return l, errors.New("同じIDに異なる配布元があります。先に登録を解除してください。")
			}
			if e = applyPack(s, r.Pack); e != nil {
				return l, e
			}
		}
	case "auto", "rollback", "remove":
		if i < 0 {
			return l, bad
		}
		s := &l.Sources[i]
		switch r.Op {
		case "auto":
			if !validFeed(s.URL) {
				return l, bad
			}
			s.Auto = r.Auto
		case "rollback":
			if s.Previous == nil {
				return l, bad
			}
			s.Pack = *s.Previous
			s.Previous = nil
			s.Auto = false
			s.Message = "前の版に戻しました"
		case "remove":
			delete(l.Footers, r.ID)
			if l.ActiveID == r.ID {
				l.ActiveID = ""
				l.Active = nil
			}
			l.Sources = append(l.Sources[:i], l.Sources[i+1:]...)
		}
	case "restore":
		if !validLibrary(r.Backup) {
			return l, bad
		}
		l.ActiveID = ""
		l.Active = nil // Restore untrusted profiles as inactive.
		l.Footers = r.Backup.Footers
		l.Personal = r.Backup.Personal
		l.Sources = r.Backup.Sources
		for j := range l.Sources {
			l.Sources[j].Auto = false
		}
	default:
		return l, bad
	}
	e = p.save(&l)
	if e == nil && (removedActive || r.Op == "region" || r.Op == "activate" || r.Op == "restore") {
		p.setCapture(l.effective())
	}
	return l, e
}
func (p *player) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; worker-src 'self'; manifest-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; frame-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	name := strings.TrimPrefix(r.URL.Path, "/play/")
	if name == "" {
		name = "index.html"
	}
	if mime := map[string]string{"tailtomy.png": "image/png", "tailtomy-192.png": "image/png", "sw.js": "text/javascript", "manifest.webmanifest": "application/manifest+json", "sample.json": "application/json", "sample.en.json": "application/json", "index.html": "text/html", "app.js": "text/javascript", "style.css": "text/css"}[name]; mime != "" && r.Method == "GET" {
		b, _ := playFiles.ReadFile("play/" + name)
		if name == "index.html" {
			b = bytes.Replace(b, []byte("<html "), []byte(fmt.Sprintf(`<html data-width="%d" data-height="%d" data-fixed="%t" `, p.width, p.height, p.fixedResolution)), 1)
		}
		if name == "index.html" && (p.offline || !navigationEnabled()) {
			b = bytes.Replace(b, []byte("<html "), []byte(`<html data-offline="true" `), 1)
		}
		if mime != "image/png" {
			mime += "; charset=utf-8"
		}
		w.Header().Set("Content-Type", mime)
		if name == "app.js" {
			io.WriteString(w, localeScript)
		}
		w.Write(b)
		if name == "style.css" {
			io.WriteString(w, languageCSS)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fail := func(s string) { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error": s}) }
	if (name == "monitor" || name == "preview") && r.Header.Get("X-RBR-Play") == "1" {
		p.monitorAPI(w, r, name)
		return
	}
	if name != "data" || r.Header.Get("X-RBR-Play") != "1" {
		w.WriteHeader(403)
		return
	}
	if r.Method == "GET" {
		l, e := p.load()
		if e != nil {
			fail("読み込みに失敗しました。")
			return
		}
		json.NewEncoder(w).Encode(l)
		return
	}
	var x request
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLibrary+1024))
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || e != nil || decodeJSON(b, &x) != nil {
		fail("入力形式またはサイズを確認してください。")
		return
	}
	switch x.Op {
	case "back", "forward", "reload", "scrollLeft", "scrollRight":
		if p.history == nil || x.URL != "" {
			fail("この配信ではページを操作できません。")
			return
		}
		if p.history(r.Context(), x.Op) != nil {
			if x.Op == "scrollLeft" || x.Op == "scrollRight" {
				fail("横スクロールを送信できませんでした。")
			} else if x.Op == "reload" {
				fail("ページを再読み込みできませんでした。")
			} else if x.Op == "back" {
				fail("前のページに戻れませんでした。")
			} else {
				fail("次のページに進めませんでした。")
			}
			return
		}
		w.Write([]byte("{}"))
		return
	case "location":
		if p.location == nil || (p.offline || !navigationEnabled()) {
			fail("接続先を表示できません。")
			return
		}
		address, err := p.location(r.Context())
		if err != nil || !displayAddress.MatchString(address) {
			address = ""
		}
		json.NewEncoder(w).Encode(map[string]string{"url": address})
		return
	case "current":
		if p.currentURL == nil || (p.offline || !navigationEnabled()) {
			fail("この配信ではURL取得を使えません。")
			return
		}
		address, err := p.currentURL(r.Context())
		if err != nil {
			fail(err.Error())
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"url": address})
		return
	case "parse":
		v, err := parsePack([]byte(x.Text))
		if err != nil {
			fail(err.Error())
			return
		}
		json.NewEncoder(w).Encode(v)
		return
	case "preview":
		v, e := p.fetch(r.Context(), x.URL)
		if e != nil {
			fail(e.Error())
			return
		}
		json.NewEncoder(w).Encode(v)
		return
	case "refresh":
		if e = p.refresh(x.ID, false); e != nil {
			fail("購読先を確認できません。")
			return
		}
		l, err := p.load()
		if err != nil {
			fail("読み込みに失敗しました。")
			return
		}
		json.NewEncoder(w).Encode(l)
		return
	case "open":
		if p.navigate == nil || p.navigate(r.Context(), x.URL) != nil {
			fail("配信中のタブで開けませんでした。URLと専用ブラウザの接続を確認してください。")
			return
		}
		w.Write([]byte("{}"))
		return
	}
	l, e := p.change(x)
	if e != nil {
		fail(e.Error())
		return
	}
	json.NewEncoder(w).Encode(l)
}

func webAddress(s string) bool {
	if len(s) > 4096 || strings.IndexFunc(s, func(r rune) bool { return r <= ' ' || r == '\\' || r == 127 }) >= 0 {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}
