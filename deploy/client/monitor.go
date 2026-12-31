package main

import (
	"crypto/ecdh"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	push "github.com/SherClockHolmes/webpush-go"
	"io"
	"math/bits"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Compare an 8x8 grid over the selected rectangle. Only the latest preview stays in memory.
type detector struct {
	last    []byte
	changes []uint64
	moving  int
	armed   bool
}

func (d *detector) observe(next []byte) (int, bool) { return d.sample(next, 4, 75) }
func (d *detector) sample(next []byte, frameCount, match int) (int, bool) {
	prev := d.last
	d.last = next
	if prev == nil {
		return -1, false
	}
	var mask uint64
	for i := 0; i < 64; i++ {
		sum := 0
		for j := i * 64; j < i*64+64; j++ {
			diff := int(prev[j]) - int(next[j])
			if diff < 0 {
				diff = -diff
			}
			sum += diff
		}
		if sum >= 640 {
			mask |= 1 << i
		}
	}
	d.changes = append(d.changes, mask)

	if len(d.changes) < frameCount-1 {
		return -1, false
	}
	var union uint64
	for _, v := range d.changes {
		union |= v
	}
	d.changes = d.changes[1:]
	n := bits.OnesCount64(union)
	if (64-n)*100 < match*64 {
		d.moving++
		if d.moving >= 2 {
			d.armed = true
		}
		return n, false
	}
	stalled := d.armed
	d.armed = false
	d.moving = 0
	return n, stalled
}

type pushPrefs struct {
	Private, Public, Origin string
	Sub                     push.Subscription
	Enabled                 bool
	Stop                    int64
}
type monitor struct {
	sync.Mutex
	prefs    pushPrefs
	detector detector
	config   profile
	png      []byte
	captured int64
	size     [2]int
	blocks   int
	message  string
}

func (p *player) initMonitor() error {
	if _, e := p.db.Exec("CREATE TABLE IF NOT EXISTS monitor(id INTEGER PRIMARY KEY, data TEXT NOT NULL)"); e != nil {
		return e
	}
	m := &p.monitor
	m.blocks = -1
	var b string
	e := p.db.QueryRow("SELECT data FROM monitor WHERE id=1").Scan(&b)
	if e == sql.ErrNoRows {
		m.prefs.Private, m.prefs.Public, e = push.GenerateVAPIDKeys()
		if e != nil {
			return e
		}
		return p.savePrefs(m.prefs)
	}
	if e != nil {
		return e
	}
	return json.Unmarshal([]byte(b), &m.prefs)
}
func (p *player) savePrefs(v pushPrefs) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = p.db.Exec("INSERT OR REPLACE INTO monitor(id,data) VALUES(1,?)", string(b))
	if e == nil {
		p.monitor.prefs = v
	}
	return e
}
func (p *player) setCapture(cfg profile) {
	m := &p.monitor
	m.Lock()
	m.config = cfg
	m.png = nil
	m.captured = 0
	m.detector = detector{}
	m.blocks = -1
	m.Unlock()
	if p.captureConfig != nil && p.captureConfig(cfg.Interval, *cfg.Region) != nil {
		m.Lock()
		m.message = "監視設定の反映に失敗しました。配信を再起動してください。"
		m.Unlock()
	}
}
func (p *player) collect(samples <-chan []byte) {
	for {
		select {
		case <-p.ctx.Done():
			return
		case b := <-samples:
			var frame struct {
				PNG, Points []byte
				Interval    int
				Region      region
				CapturedAt  int64
				Size        [2]int
			}
			if json.Unmarshal(b, &frame) != nil || len(frame.Points) != 4096 || len(frame.PNG) == 0 {
				continue
			}
			m := &p.monitor
			m.Lock()
			if m.config.Region == nil || frame.Region != *m.config.Region || frame.Interval != m.config.Interval {
				m.Unlock()
				continue
			}
			if m.size != frame.Size || frame.CapturedAt-m.captured > int64(2*m.config.Interval+1)*1000 {
				m.detector = detector{}
			}
			m.png, m.captured, m.size = frame.PNG, frame.CapturedAt, frame.Size
			if m.prefs.Enabled {
				var stop bool
				m.blocks, stop = m.detector.sample(frame.Points, m.config.Frames, m.config.Region.Match)
				if stop {
					prefs := m.prefs
					prefs.Stop = m.captured
					if p.savePrefs(prefs) != nil {
						m.message = "検知時刻を保存できませんでした"
					}
					if prefs.Sub.Endpoint != "" {
						go p.sendPush(prefs, false, m.config.Message)
					}
				}
			}
			m.Unlock()
		}
	}
}
func validSub(s push.Subscription) bool {
	u, e := url.Parse(s.Endpoint)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Host != u.Hostname() || !strings.HasSuffix(u.Host, ".push.apple.com") || len(u.Path) < 2 || u.Fragment != "" {
		return false
	}
	a, e := base64.RawURLEncoding.DecodeString(s.Keys.Auth)
	if e != nil || len(a) != 16 {
		return false
	}
	k, e := base64.RawURLEncoding.DecodeString(s.Keys.P256dh)
	if e != nil {
		return false
	}
	_, e = ecdh.P256().NewPublicKey(k)
	return e == nil
}
func (p *player) sendPush(v pushPrefs, test bool, message string) bool {
	if !validSub(v.Sub) {
		return false
	}
	text := "画面の動きが止まりました。状況を確認してください。"
	if !test && message != "" {
		b, _ := json.Marshal(map[string]string{"body": message})
		text = string(b)
	}
	if test {
		text = "テスト通知です。"
	}
	if p.screen != "" && p.screen != "main" {
		payload := map[string]string{"screen": p.screen}
		if !test && message != "" {
			payload["body"] = message
		}
		if test {
			payload["body"] = text
			payload["test"] = "1"
		}
		b, _ := json.Marshal(payload)
		text = string(b)
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := push.SendNotificationWithContext(p.ctx, []byte(text), &v.Sub, &push.Options{HTTPClient: client, Subscriber: v.Origin, VAPIDPublicKey: v.Public, VAPIDPrivateKey: v.Private, TTL: 300})
	ok := false
	if e == nil {
		res.Body.Close()
		ok = res.StatusCode >= 200 && res.StatusCode < 300
	}
	m := &p.monitor
	m.Lock()
	defer m.Unlock()
	if m.prefs.Sub.Endpoint == v.Sub.Endpoint {
		m.message = "送信失敗・通知を再登録してください"
		if ok {
			m.message = "通知サービスに送信済み"
		}
	}
	return ok
}
func (p *player) monitorAPI(w http.ResponseWriter, r *http.Request, name string) {
	m := &p.monitor
	if name == "preview" {
		m.Lock()
		b := m.png
		m.Unlock()
		if r.Method != "GET" || len(b) == 0 {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(b)
		return
	}
	fail := func() {
		w.WriteHeader(400)
		io.WriteString(w, `{"error":"通知の登録・設定に失敗しました。iPhoneのホーム画面から開いてください。"}`)
	}
	if r.Method == "POST" {
		var x struct {
			Op      string
			Enabled bool
			Sub     push.Subscription
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
		if e != nil || json.Unmarshal(b, &x) != nil {
			fail()
			return
		}
		m.Lock()
		v := m.prefs
		switch x.Op {
		case "toggle":
			v.Enabled = x.Enabled
		case "subscribe":
			if !validSub(x.Sub) || !strings.HasPrefix(r.Header.Get("Origin"), "https://") {
				m.Unlock()
				fail()
				return
			}
			v.Sub = x.Sub
			v.Origin = r.Header.Get("Origin")
		case "unsubscribe":
			v.Sub = push.Subscription{}
			v.Origin = ""
		case "test":
			m.Unlock()
			if !p.sendPush(v, true, "") {
				fail()
				return
			}
		default:
			m.Unlock()
			fail()
			return
		}
		if x.Op != "test" {
			if p.savePrefs(v) != nil {
				m.Unlock()
				fail()
				return
			}
			if x.Op == "toggle" {
				m.detector = detector{}
				m.blocks = -1
			} else {
				m.message = ""
			}
			m.Unlock()
		}
	} else if r.Method != "GET" {
		fail()
		return
	}
	m.Lock()
	defer m.Unlock()
	json.NewEncoder(w).Encode(map[string]any{"enabled": m.prefs.Enabled, "publicKey": m.prefs.Public, "subscribed": m.prefs.Sub.Endpoint != "", "captured": m.captured, "stop": m.prefs.Stop, "blocks": m.blocks, "message": m.message})
}
