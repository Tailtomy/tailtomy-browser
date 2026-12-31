package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// Names are display labels only. Only generated IDs become storage suffixes.
type screenSpec struct {
	ID, Name        string
	Auto, Offline   bool
	FixedResolution bool
	Width, Height   int
}
type screenFleet struct {
	sync.Mutex
	owner           *app
	user, path      string
	defaults        settings
	specs           []screenSpec
	runs            map[string]*screenRun
	failures        map[string]string
	closing         bool
	private, public string
}
type screenRun struct {
	id                string
	display           int
	fleet             *screenFleet
	stop, ready, done chan struct{}
	handler           http.Handler
}

var screenID = regexp.MustCompile("^(main|[a-f0-9]{16})$")

func (a *app) suffix() string {
	if a.instance == nil || a.instance.id == "main" {
		return ""
	}
	return "-" + a.instance.id
}
func (a *app) endpointURL() string {
	if a.backendURL != "" {
		return a.backendURL
	}
	return local
}
func (s screenSpec) config(base settings) settings {
	base.FixedResolution = s.FixedResolution
	if s.Width != 0 || s.Height != 0 {
		base.Width = s.Width
		base.Height = s.Height
	}
	if s.ID != "main" {
		base.StartURL = "template"
	}
	if s.Offline {
		base.Online = false
		base.StartURL = ""
	}
	return base
}
func validScreens(list []screenSpec, cfg settings) bool {
	names := map[string]bool{}
	ids := map[string]bool{}
	for _, s := range list {
		key := strings.ToLower(strings.TrimSpace(s.Name))
		if key == "" || utf8.RuneCountInString(s.Name) > 48 || strings.ContainsAny(s.Name, "\r\n\t") || names[key] || ids[s.ID] || !screenID.MatchString(s.ID) || !s.config(cfg).valid() {
			return false
		}
		ids[s.ID] = true
		names[key] = true
	}
	return len(list) > 0
}

// Reject misspelled options (especially Offline). Older previews wrote FPS.
func decodeProfiles(data []byte, specs *[]screenSpec) error {
	var entries []struct {
		screenSpec
		FPS int
	}
	if err := decodeJSON(data, &entries); err != nil {
		return err
	}
	for _, entry := range entries {
		*specs = append(*specs, entry.screenSpec)
	}
	return nil
}
func newFleet(a *app, user string, cfg settings) (*screenFleet, error) {
	f := &screenFleet{owner: a, user: user, path: filepath.Join(filepath.Dir(a.path), "profiles.json"), defaults: cfg, runs: map[string]*screenRun{}, failures: map[string]string{}}
	data, e := os.ReadFile(f.path)
	if os.IsNotExist(e) {
		f.specs = []screenSpec{{ID: "main", Name: "Main", Auto: true}}
	} else if e != nil || decodeProfiles(data, &f.specs) != nil || !validScreens(f.specs, cfg) {
		return nil, os.ErrInvalid
	}
	return f, nil
}

// One Web Push registration per origin. Subscriptions and rules remain per screen.
func (f *screenFleet) usePushKey(p *player) error {
	f.Lock()
	defer f.Unlock()
	if f.private == "" {
		src := p
		if p.screen != "main" {
			var err error
			src, err = openPlayer(filepath.Dir(f.path))
			if err != nil {
				return err
			}
			defer src.close()
		}
		f.private = src.monitor.prefs.Private
		f.public = src.monitor.prefs.Public
	}
	v := p.monitor.prefs
	if v.Public == f.public {
		return nil
	}
	v.Public = f.public
	v.Private = f.private
	return p.savePrefs(v)
}
func (f *screenFleet) autoStart() {
	for _, s := range slices.Clone(f.specs) {
		if !s.Auto {
			continue
		}
		f.Lock()
		r := f.startLocked(s)
		f.Unlock()
		select {
		case <-r.ready:
		case <-r.done:
		}
	}
}
func (f *screenFleet) startLocked(s screenSpec) *screenRun {
	// Private /tmp does not isolate the abstract X11 socket on WSL.
	used := map[int]bool{}
	for _, run := range f.runs {
		used[run.display] = true
	}
	display := 110
	for used[display] {
		display++
	}
	r := &screenRun{id: s.ID, display: display, fleet: f, stop: make(chan struct{}), ready: make(chan struct{}), done: make(chan struct{})}
	f.runs[s.ID] = r
	delete(f.failures, s.ID)
	path := f.owner.path
	if s.ID != "main" {
		path = filepath.Join(filepath.Dir(path), "profiles", s.ID, "stream.json")
	}
	child := &app{path: path, instance: r, actions: f.owner.actions}
	go func() {
		child.runScreen(f.user, s.config(f.defaults))
		f.Lock()
		if v := child.current(); v.State == "error" {
			f.failures[s.ID] = v.Message
		}
		delete(f.runs, s.ID)
		close(r.done)
		f.Unlock()
	}()
	return r
}
func (r *screenRun) publish(a *app, p *player, password string) {
	f := r.fleet
	f.Lock()
	defer f.Unlock()
	select {
	case <-r.stop:
		return
	default:
	}
	if r.id == "main" {
		f.owner.Lock()
		f.owner.player = p
		f.owner.backendID = a.backendID
		f.owner.Unlock()
	}
	if a.warning != "" {
		f.failures[r.id] = a.warning
	}
	r.handler = a.mediaHandler(p, password)
	close(r.ready)
}
func (r *screenRun) withdraw() {
	r.fleet.Lock()
	r.handler = nil
	r.fleet.Unlock()
}
func (r *screenRun) halt() {
	r.handler = nil
	select {
	case <-r.stop:
	default:
		close(r.stop)
	}
}
func (f *screenFleet) close() {
	f.Lock()
	f.closing = true
	var runs []*screenRun
	for _, r := range f.runs {
		r.halt()
		runs = append(runs, r)
	}
	f.Unlock()
	for _, r := range runs {
		<-r.done
	}
}

type profileRow struct {
	screenSpec
	State, Error string
}

func (f *screenFleet) rowsLocked() []profileRow {
	rows := []profileRow{}
	for _, s := range f.specs {
		state := "stopped"
		if run := f.runs[s.ID]; run != nil {
			state = "starting"
			if run.handler != nil {
				state = "running"
			}
			select {
			case <-run.stop:
				state = "stopping"
			default:
			}
		}
		rows = append(rows, profileRow{s, state, f.failures[s.ID]})
	}
	return rows
}

func (f *screenFleet) admin(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	if f.closing {
		w.WriteHeader(409)
		return
	}
	if r.Method == "GET" {
		rows := f.rowsLocked()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rows)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" {
		w.WriteHeader(403)
		return
	}
	var x struct {
		Op, ID, Name  string
		Auto, Offline bool
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&x) != nil || d.Decode(new(any)) != io.EOF {
		w.WriteHeader(400)
		return
	}
	if err := f.changeLocked(x.Op, screenSpec{ID: x.ID, Name: x.Name, Auto: x.Auto, Offline: x.Offline}); err != nil {
		w.WriteHeader(409)
		return
	}
	w.WriteHeader(204)
}
func (f *screenFleet) changeLocked(op string, s screenSpec) error {
	list := slices.Clone(f.specs)
	i := slices.IndexFunc(list, func(t screenSpec) bool { return t.ID == s.ID })
	run := f.runs[s.ID]
	if op != "add" && i < 0 {
		return os.ErrNotExist
	}
	s.Name = strings.TrimSpace(s.Name)
	switch op {
	case "start":
		if run != nil {
			return os.ErrExist
		}
		f.startLocked(list[i])
		return nil
	case "stop":
		if run == nil {
			return os.ErrNotExist
		}
		run.halt()
		return nil
	case "add":
		if s.ID != "" {
			return os.ErrInvalid
		}
		key, e := randomSecret()
		if e != nil {
			return e
		}
		s.ID = key[:16]
		list = append(list, s)
	case "edit":
		s.Width, s.Height, s.FixedResolution = list[i].Width, list[i].Height, list[i].FixedResolution
		list[i] = s
	case "delete":
		if run != nil || len(list) == 1 {
			return errors.New("stop first or keep one profile")
		}
		list = slices.Delete(list, i, i+1)
	default:
		return os.ErrInvalid
	}
	if !validScreens(list, f.defaults) {
		return os.ErrInvalid
	}
	data, e := json.MarshalIndent(list, "", "  ")
	if e != nil {
		return e
	}
	if e = privateWrite(f.path, data); e != nil {
		return e
	}
	f.specs = list
	if op == "add" && s.Auto {
		f.startLocked(s)
	}
	return nil
}

type screenLabel struct{ ID, Name string }

func (f *screenFleet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/profiles" {
		w.WriteHeader(404)
		return
	}
	if path == "/play/screens" {
		if r.Method != "GET" || r.Header.Get("X-RBR-Play") != "1" {
			w.WriteHeader(403)
			return
		}
		f.Lock()
		list := []screenLabel{}
		for _, s := range f.specs {
			if run := f.runs[s.ID]; run != nil && run.handler != nil {
				list = append(list, screenLabel{s.ID, s.Name})
			}
		}
		f.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
		return
	}
	id := "main"
	for _, prefix := range []string{"/play/p/", "/s/"} {
		if strings.HasPrefix(path, prefix) {
			var rest string
			var ok bool
			id, rest, ok = strings.Cut(strings.TrimPrefix(path, prefix), "/")
			if !ok || !screenID.MatchString(id) || id == "main" {
				w.WriteHeader(404)
				return
			}
			path = "/" + rest
			if prefix == "/play/p/" {
				path = "/play/" + rest
			} else if strings.HasPrefix(path, "/play/") {
				w.WriteHeader(404)
				return
			}
			r = r.Clone(r.Context())
			r.URL.Path = path
			r.URL.RawPath = ""
			break
		}
	}
	f.Lock()
	var target http.Handler
	if run := f.runs[id]; run != nil {
		target = run.handler
	}
	fallback := ""
	if target == nil {
		for _, s := range f.specs {
			if run := f.runs[s.ID]; run != nil && run.handler != nil {
				fallback = s.ID
				break
			}
		}
	}
	f.Unlock()
	if target == nil {
		if r.Method == "GET" && (path == "/play/" || path == "/play/index.html") {
			if fallback != "" {
				dest := "/play/"
				if fallback != "main" {
					dest += "p/" + fallback + "/"
				}
				http.Redirect(w, r, dest, http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, `<!doctype html><meta name="viewport" content="width=device-width"><meta http-equiv="refresh" content="8"><title>Tailtomy Browser</title><body style="background:#101723;color:white;text-align:center;padding:12vh 1em;font:16px system-ui"><h2>Tailtomy Browser</h2>配信中のプロファイルはありません。<p>No active profiles.</p><a style="color:#64e2c8" href="/play/">再読み込み / Reload</a>`)
			return
		}
		if r.Method == "GET" && (path == "/play/sw.js" || path == "/play/tailtomy-192.png" || path == "/play/manifest.webmanifest" || path == "/play/tailtomy.png") {
			new(player).ServeHTTP(w, r)
			return
		}
		w.WriteHeader(404)
		return
	}
	target.ServeHTTP(w, r)
}
