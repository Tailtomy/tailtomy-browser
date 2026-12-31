package main

import (
	"os"
	"slices"
	"testing"
)

func TestLayouts(t *testing.T) {
	for _, name := range []string{"play/sample.json", "play/sample.en.json", "play/layout.yaml", "play/pages.yaml", "play/pages.en.yaml"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		pack, err := parsePack(raw)
		if err != nil || pack.Profile == nil || pack.Items == nil {
			t.Fatal(name)
		}
	}
	for _, s := range []string{"frameCount: 1", "region: {right: 100, bottom: 101, matchPercent: 75}", "intervalSeconds: 61", "buttons: [reload,reload]", "homeUrl: 'javascript:void(0)'", "startUrl: 'https://user:password@example.org/'", "encoder: anything", "message: &ref text", "hidden: [notify]", "message: !custom example", "message: test\n---\n{}"} {
		if _, err := parsePack([]byte("schema: 1\nid: sample\nrevision: 1\ntitle: Example\nprofile:\n  name: Demo\n  " + s)); err == nil {
			t.Fatal(s)
		}
	}
}
func TestLayoutLifecycle(t *testing.T) {
	p, err := openPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	var interval, height int
	p.captureConfig = func(i int, r region) error { interval, height = i, r.Bottom; return nil }
	a := pack{Schema: 1, ID: "layout", Title: "Test", Revision: 1, Profile: &profile{Name: "Test", Region: &region{Right: 100, Bottom: 50, Match: 75}, Interval: 8}}
	var l library
	apply := func(r request) {
		t.Helper()
		r.Rev = l.Rev
		l, err = p.change(r)
		if err != nil {
			t.Fatal(err)
		}
	}
	apply(request{Op: "import", Pack: a})
	if l.Active != nil {
		t.Fatal("implicit activation")
	}
	apply(request{Op: "activate", ID: a.ID})
	if interval != 8 || height != 50 {
		t.Fatal("capture")
	}
	b := a
	b.Revision++
	b.Profile = &profile{Name: "Another", HomeURL: "https://example.org/"}
	if sameDestinations(a, b) {
		t.Fatal("unsafe automatic update")
	}
	apply(request{Op: "import", Pack: b})
	if l.Active.Name != "Test" {
		t.Fatal("implicit replacement")
	}
	apply(request{Op: "remove", ID: a.ID})
	if l.Active != nil || interval != 5 || height != 100 {
		t.Fatal("reset")
	}
}

func TestMatchBoundary(t *testing.T) {
	for _, v := range []struct {
		match, changed int
		stop           bool
	}{{75, 16, true}, {75, 17, false}, {60, 25, true}, {60, 26, false}, {100, 0, true}, {100, 1, false}} {
		d := detector{armed: true}
		a, b := make([]byte, 4096), make([]byte, 4096)
		for i := 0; i < v.changed*64; i++ {
			b[i] = 100
		}
		for _, frame := range [][]byte{a, b, b} {
			if n, _ := d.sample(frame, 4, v.match); n != -1 {
				t.Fatal("early")
			}
		}
		if n, stop := d.sample(b, 4, v.match); n != v.changed || stop != v.stop {
			t.Fatal(v, n, stop)
		}
	}
}
func TestManualRegion(t *testing.T) {
	dir := t.TempDir()
	p, err := openPlayer(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []region{{0, 0, 100, 100, 0}, {0, 0, 100, 100, 101}, {80, 0, 70, 100, 75}, {0, 25, 100, 34, 75}, {-1, 0, 100, 100, 75}} {
		if _, err := p.change(request{Op: "region", Region: &r}); err == nil {
			t.Fatal("invalid", r)
		}
	}
	r := region{5, 50, 90, 100, 60}
	l, err := p.change(request{Op: "region", Region: &r})
	if err != nil {
		t.Fatal(err)
	}
	p.close()
	p, err = openPlayer(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	loaded, err := p.load()
	if err != nil || *loaded.effective().Region != r {
		t.Fatal("persistence")
	}
	l, err = p.change(request{Op: "region", Rev: l.Rev})
	if err != nil || *l.effective().Region != (region{0, 0, 100, 100, 75}) {
		t.Fatal("reset")
	}
}

func TestTemplatePages(t *testing.T) {
	raw, err := os.ReadFile("play/pages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	sample, err := parsePack(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(sample.Profile.Pages) != 5 || sample.Profile.Pages[1].Cycle != "week" {
		t.Fatal("lost page order or cycle")
	}
	for _, bad := range []string{
		"pages: [{id: a, title: A, kind: task}, {id: a, title: B, kind: task}]",
		"pages: [{id: bad/id, title: Test, kind: growth}]",
		"pages: [{id: a, title: Test, kind: notify}]",
		"pages: [{id: a, title: Test, kind: growth, cycle: day}]",
		"pages: [{id: a, title: Test, kind: task, cycle: invalid}]",
		"pages: [{id: a, kind: task}]",
	} {
		if _, e := parsePack([]byte("schema: 1\nid: test\ntitle: Test\nrevision: 1\nprofile:\n  name: Test\n  " + bad)); e == nil {
			t.Fatal(bad)
		}
	}
	for _, id := range []any{"skills", "missing", false, nil} {
		sample.Items[0]["pageId"] = id
		if validPack(sample) {
			t.Fatalf("invalid reference %v accepted", id)
		}
	}
	sample.Items[0]["pageId"] = "daily"
	plain := &profile{Name: "Plain"}
	empty := &profile{Name: "Plain", Pages: []layoutPage{}}
	if sameProfile(plain, empty) {
		t.Fatal("explicit no pages mistaken for defaults")
	}
	db, err := openPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	var l library
	change := func(r request) {
		t.Helper()
		r.Rev = l.Rev
		l, err = db.change(r)
		if err != nil {
			t.Fatal(err)
		}
	}
	change(request{Op: "import", Pack: sample})
	change(request{Op: "activate", ID: sample.ID})
	change(request{Op: "write", Personal: []byte(`{"items":{"a":{"kind":"task","title":"test","pageId":"weekly","pageOwner":"planner"}},"counts":{"a|week|2026-01-05":1},"hide":{},"patch":{}}`)})
	updated := sample
	updated.Profile = empty
	updated.Items = nil
	updated.Revision++
	if sameDestinations(sample, updated) {
		t.Fatal("layout changes require review")
	}
	change(request{Op: "import", Pack: updated})
	if len(l.Active.Pages) != 5 {
		t.Fatal("implicit layout change")
	}
	change(request{Op: "activate", ID: sample.ID})
	l, err = db.load()
	if err != nil || l.Active.Pages == nil || len(l.Active.Pages) != 0 || !validPersonal(l.Personal) {
		t.Fatal("missing layout or records")
	}
}

func TestFooterPreferences(t *testing.T) {
	db, err := openPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	raw, err := os.ReadFile("play/pages.yaml")
	if err != nil {
		t.Fatal(err)
	}
	pack, err := parsePack(raw)
	if err != nil {
		t.Fatal(err)
	}
	var l library
	change := func(r request) {
		t.Helper()
		r.Rev = l.Rev
		l, err = db.change(r)
		if err != nil {
			t.Fatal(err)
		}
	}
	change(request{Op: "footer", Footer: []string{"event"}})
	pack.Profile.Footer = []string{"daily", "weekly"}
	change(request{Op: "import", Pack: pack})
	change(request{Op: "activate", ID: pack.ID})
	for _, bad := range [][]string{{"unknown"}, {"daily", "daily"}, {"daily", "weekly", "skills", "links"}} {
		if _, err = db.change(request{Rev: l.Rev, Op: "footer", Footer: bad}); err == nil {
			t.Fatal("bad selection", bad)
		}
		invalid := *pack.Profile
		invalid.Footer = bad
		if invalid.valid() {
			t.Fatal("bad defaults", bad)
		}
	}
	change(request{Op: "footer", Footer: []string{"links", "skills", "weekly"}})
	pack.Revision++
	pack.Profile.Pages[2].Title = "Updated"
	pack.Profile.Pages = pack.Profile.Pages[:4]
	pack.Profile.Footer = []string{"projects"}
	change(request{Op: "import", Pack: pack})
	if len(l.Footers[pack.ID]) != 3 {
		t.Fatal("changed before applying")
	}
	change(request{Op: "activate", ID: pack.ID})
	change(request{Op: "activate"})
	change(request{Op: "activate", ID: pack.ID})
	if !slices.Equal(l.Footers[pack.ID], []string{"skills", "weekly"}) || !slices.Equal(l.Footers[""], []string{"event"}) {
		t.Fatal(l.Footers)
	}
	change(request{Op: "footer", Footer: []string{}})
	l, err = db.load()
	if err != nil || l.Footers[pack.ID] == nil {
		t.Fatal("explicit empty lost", err)
	}
	change(request{Op: "restore", Backup: l})
	change(request{Op: "activate", ID: pack.ID})
	if l.Footers[pack.ID] == nil {
		t.Fatal("backup lost preferences")
	}
	change(request{Op: "footer"})
	if _, ok := l.Footers[pack.ID]; ok {
		t.Fatal("reset failed")
	}
	if !slices.Equal(l.Active.Footer, []string{"projects"}) {
		t.Fatal("missing new default")
	}
}

func TestLayoutNameCompatibility(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{`{"schema":1,"id":"example","title":"Template","revision":1,"profile":{}}`, "Template"},
		{"schema: 1\nid: example\ntitle: Template\nrevision: 1\nprofile:\n  position: bottom\n", "Template"},
		{`{"schema":1,"id":"example","title":"Template","revision":1,"profile":{"name":"Legacy"}}`, "Legacy"},
	} {
		p, e := parsePack([]byte(tt.src))
		if e != nil || p.Profile == nil || p.Profile.Name != tt.want || !validPack(p) {
			t.Fatal(tt.want, e)
		}
	}
}
