package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type shortcut struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Coordinates are percentages from the top-left corner. Bounds are exclusive.
type region struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
	Match  int `json:"matchPercent"`
}

func (r region) valid() bool {
	return r.Left >= 0 && r.Top >= 0 && r.Right <= 100 && r.Bottom <= 100 && r.Left <= r.Right-10 && r.Top <= r.Bottom-10 && r.Right >= 10 && r.Bottom >= 10 && r.Match >= 1 && r.Match <= 100
}
func (l library) effective() profile {
	cfg := l.Active.normalized()
	if l.Override != nil {
		cfg.Region = l.Override
	}
	return cfg
}

type layoutPage struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Cycle string `json:"cycle,omitempty"`
}

type profile struct {
	// Missing pages use the legacy layout. An explicit [] is a stream-only layout.
	Footer     []string          `json:"footer,omitzero"`
	Pages      []layoutPage      `json:"pages,omitzero"`
	Name       string            `json:"name"`
	HomeLabel  string            `json:"homeLabel,omitempty"`
	HomeURL    string            `json:"homeUrl,omitempty"`
	StartURL   string            `json:"startUrl,omitempty"`
	Position   string            `json:"position,omitempty"`
	Buttons    []string          `json:"buttons,omitempty"`
	Shortcuts  []shortcut        `json:"shortcuts,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	Categories []string          `json:"categories,omitempty"`
	Stages     []string          `json:"stages,omitempty"`
	Hidden     []string          `json:"hidden,omitempty"`
	Reset      int               `json:"dailyResetHour"`
	Interval   int               `json:"intervalSeconds,omitempty"`
	Frames     int               `json:"frameCount,omitempty"`
	Region     *region           `json:"region,omitempty"`
	Message    string            `json:"message,omitempty"`
}

func (v *profile) normalized() profile {
	var result profile
	if v != nil {
		result = *v
	}
	if result.Position == "" {
		result.Position = "bottom"
	}
	if result.Interval == 0 {
		result.Interval = 5
	}
	if result.Frames == 0 {
		result.Frames = 4
	}
	if result.Region == nil {
		result.Region = &region{Right: 100, Bottom: 100, Match: 75}
	}
	return result
}
func allowedKeys(values, allowed []string) bool {
	for i, v := range values {
		if !slices.Contains(allowed, v) || slices.Contains(values[:i], v) {
			return false
		}
	}
	return true
}
func (v *profile) visibleIDs() []string {
	n := v.normalized()
	var ids []string
	if n.Pages == nil {
		for _, k := range []string{"task", "growth", "exchange", "material", "event", "bookmark"} {
			if !slices.Contains(n.Hidden, k) {
				ids = append(ids, k)
			}
		}
	} else {
		for _, p := range n.Pages {
			if !slices.Contains(n.Hidden, p.Kind) {
				ids = append(ids, p.ID)
			}
		}
	}
	return ids
}

func (v *profile) valid() bool {
	if v == nil {
		return true
	}
	n := v.normalized()
	text := func(s string) bool {
		return strings.TrimSpace(s) != "" && len(s) <= 180 && !strings.ContainsAny(s, "\r\n\x00")
	}
	sections := []string{"task", "growth", "exchange", "material", "event", "bookmark"}
	if !text(n.Name) || len(n.HomeLabel) > 180 || len(n.Message) > 480 || n.Reset < 0 || n.Reset > 23 || n.Interval < 2 || n.Interval > 60 || n.Frames < 2 || n.Frames > 12 || !n.Region.valid() ||
		!slices.Contains([]string{"top", "bottom", "hidden"}, n.Position) || len(n.Shortcuts) > 12 ||
		!allowedKeys(n.Buttons, []string{"back", "forward", "reload", "scrollLeft", "scrollRight", "bookmarks", "monitor"}) ||
		!allowedKeys(n.Hidden, sections) || len(n.Categories) > 50 || len(n.Stages) > 50 {
		return false
	}
	if len(n.Pages) > 50 || len(n.Footer) > 3 || !allowedKeys(n.Footer, n.visibleIDs()) {
		return false
	}
	seen := make(map[string]bool)
	for _, page := range n.Pages {
		if !idRE.MatchString(page.ID) || seen[page.ID] || !text(page.Title) || !slices.Contains(sections, page.Kind) {
			return false
		}
		if page.Cycle != "" && ((page.Kind != "task" && page.Kind != "exchange") || !slices.Contains([]string{"day", "week", "month", "once"}, page.Cycle)) {
			return false
		}
		seen[page.ID] = true
	}
	for _, u := range []string{n.StartURL, n.HomeURL} {
		if u != "" && !webAddress(u) {
			return false
		}
	}
	for _, b := range n.Shortcuts {
		if !text(b.Label) || !webAddress(b.URL) {
			return false
		}
	}
	for k, s := range n.Labels {
		if !slices.Contains(sections, k) || !text(s) {
			return false
		}
	}
	for _, group := range [][]string{n.Categories, n.Stages} {
		for _, s := range group {
			if !text(s) {
				return false
			}
		}
	}
	return true
}

// Decode a single data-only document. Reject aliases, merge keys, tags and deep trees.
func parsePack(b []byte) (pack, error) {
	var p pack
	bad := errors.New("テンプレートの形式を確認してください。")
	if len(b) > 524288 {
		return p, bad
	}
	if !json.Valid(b) {
		d := yaml.NewDecoder(bytes.NewReader(b))
		var doc yaml.Node
		if d.Decode(&doc) != nil || d.Decode(&yaml.Node{}) != io.EOF {
			return p, bad
		}
		var safe func(*yaml.Node, int) bool
		safe = func(n *yaml.Node, depth int) bool {
			if depth > 12 || n.Anchor != "" || n.Kind == yaml.AliasNode || n.Style&yaml.TaggedStyle != 0 || n.Tag == "!!merge" {
				return false
			}
			for _, c := range n.Content {
				if !safe(c, depth+1) {
					return false
				}
			}
			return true
		}
		var value any
		if !safe(&doc, 0) || doc.Decode(&value) != nil {
			return p, bad
		}
		var err error
		b, err = json.Marshal(value)
		if err != nil || len(b) > 524288 {
			return p, bad
		}
	}
	if decodeJSON(b, &p) != nil {
		return pack{}, bad
	}
	// Older clients and the sharing site require a nonempty name on export.
	if p.Profile != nil && p.Profile.Name == "" {
		p.Profile.Name = p.Title
		if len(p.Title) > 180 || strings.ContainsAny(p.Title, "\r\n\x00") {
			p.Profile.Name = p.ID
		}
	}
	if !validPack(p) {
		return pack{}, bad
	}
	if p.Items == nil {
		p.Items = []map[string]any{}
	}
	return p, nil
}

// Unattended updates cannot silently change navigation targets or display settings.
func sameDestinations(a, b pack) bool {
	links := func(p pack) map[string]string {
		m := map[string]string{}
		for _, row := range p.Items {
			if u, _ := row["url"].(string); u != "" {
				m[row["id"].(string)] = u
			}
		}
		return m
	}
	return sameProfile(a.Profile, b.Profile) && reflect.DeepEqual(links(a), links(b))
}

func sameProfile(a, b *profile) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}
