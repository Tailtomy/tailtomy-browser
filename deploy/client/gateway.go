package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const gateway = "http://127.0.0.1:18770"
const localCookie = "rbr_local_display"

func (s settings) target() string {
	return gateway
}

func randomSecret() (string, error) {
	var value [32]byte
	_, err := rand.Read(value[:])
	return hex.EncodeToString(value[:]), err
}

// The stream cookie is separate from the panel key. It grants no management access.
func (a *app) displayCookie(w http.ResponseWriter, r *http.Request) {
	a.Lock()
	token := a.displayKey
	if a.active != nil && a.active.AuthMode == "password" {
		token = ""
	}
	a.Unlock()
	if token == "" {
		return
	}
	if c, err := r.Cookie(localCookie); err == nil && c.Value == token {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: localCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

var trialOrigin = regexp.MustCompile(`^https://rbr-v10[.][a-z0-9-]+[.]ts[.]net$`)

// Selkies caches requestPermission before the first touch. Disable only
// motion input in its own document before its modules initialize.
const noMotion = `<script>for(const key of ["DeviceMotionEvent","DeviceOrientationEvent"]){try{Object.defineProperty(window,key,{value:undefined,configurable:true})}catch{}}</script>`

func streamSensors(r *http.Response) error {
	if r.Request.URL.Path == "/selkies-core.js" {
		return receiverScript(r)
	}
	if r.Request.URL.Path != "/" || r.StatusCode != 200 || r.Request.Method != "GET" || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
		return nil
	}
	r.Header.Add("Permissions-Policy", "accelerometer=(), gyroscope=(), magnetometer=()")
	if enc := r.Header.Get("Content-Encoding"); enc != "" && enc != "identity" {
		return nil
	}
	defer r.Body.Close()
	html, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	html = bytes.Replace(html, []byte("<script"), []byte(noMotion+"<script"), 1)
	r.Body = io.NopCloser(bytes.NewReader(html))
	r.ContentLength = int64(len(html))
	r.Header.Set("Content-Length", strconv.Itoa(len(html)))
	r.Header.Del("ETag")
	return nil
}

// Only top-level player requests get an explanatory page. Preserve the
// challenge and status, and never echo request headers or credentials.
func playerDenied(w http.ResponseWriter, r *http.Request, status int, reason string) {
	if r.Method != "GET" || (r.URL.Path != "/play/" && r.URL.Path != "/play/index.html") {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "en") && english[reason] != "" {
		io.WriteString(w, `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Tailtomy Browser</title><h2>Tailtomy Browser</h2><p>`+english[reason]+`</p><a href="/play/">Try again</a></html>`)
		return
	}
	io.WriteString(w, `<!doctype html><html lang="ja"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Tailtomy Browser 接続確認</title><h2>Tailtomy Browser</h2><p>`+reason+`</p><a href="/play/">もう一度開く</a></html>`)
}

func (a *app) displayProxy(password, token string, peer func(string) bool) http.Handler {
	verify := verifier{cred: a.credentials}
	basic := a.active != nil && a.active.AuthMode == "password"

	monitorOrigin := ""
	if !basic && dedicatedSocket() != "" {
		if pinned := os.Getenv("RBR_TRIAL_ORIGIN"); trialOrigin.MatchString(pinned) {
			monitorOrigin = pinned
		}
	}
	var dispatch http.Handler
	if a.fleet != nil {
		dispatch = a.fleet
	} else {
		dispatch = a.mediaHandler(a.player, password)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := false
		v := a.current()
		if "http://"+r.Host == gateway {
			c, err := r.Cookie(localCookie)
			allowed = err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(token)) == 1
		} else if v.State == "shared" && "https://"+r.Host+"/" == v.URL {
			// Host names and identity headers alone are forgeable on loopback.
			allowed = !basic && peer(r.RemoteAddr)
		}
		expected := "https://" + r.Host
		if "http://"+r.Host == gateway {
			expected = gateway
			// Only the dedicated bridge sends the pinned origin on this endpoint.
			// The local display cookie is still required, as for all loopback traffic.
			if monitorOrigin != "" && r.Method == "POST" && r.URL.Path == "/play/monitor" && r.Header.Get("Origin") == monitorOrigin {
				expected = monitorOrigin
			}
		}
		if basic && (expected == gateway || v.State == "shared" && expected+"/" == v.URL && peer(r.RemoteAddr)) {
			c, err := r.Cookie(localCookie)
			allowed = err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(token)) == 1
			if !allowed {
				u, p, ok := r.BasicAuth()
				if !ok || !verify.check(u, p) {
					w.Header().Set("WWW-Authenticate", `Basic realm="Tailtomy Browser"`)
					playerDenied(w, r, 401, "401 ・ 配信用のユーザーIDとパスワードが必要です。認証画面が出ない場合は、共有URLをSafariで直接開いてください。")
					return
				}
				allowed = true
				http.SetCookie(w, &http.Cookie{Name: localCookie, Value: token, Path: "/", HttpOnly: true, Secure: expected != gateway, SameSite: http.SameSiteStrictMode})
			}
		}
		reason := "403 ・ 共有URLを確認できません。PCで共有中の最新のQRコードを読み直してください。"
		if expected == gateway {
			reason = "403 ・ PCの管理画面から「プレイヤーを開く」を押してください。"
		} else if !basic && v.State == "shared" && expected+"/" == v.URL {
			reason = "403 ・ Tailscale の中継元を確認できません。PCで共有だけを停止して、もう一度共有してください。"
		}
		if o := r.Header.Get("Origin"); len(r.Header.Values("Origin")) > 1 || o != expected && (o != "" || r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/play/")) {
			allowed = false
			reason = "403 ・ 接続元が一致しません。共有URLをブラウザで直接開いてください。"
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Header.Get("Sec-Fetch-Mode") != "navigate" {
			allowed = false
			reason = "403 ・ 別サイトからの読み込みを拒否しました。共有URLをブラウザで直接開いてください。"
		}
		if !allowed {
			playerDenied(w, r, 403, reason)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		dispatch.ServeHTTP(w, r)
	})
}
func (a *app) mediaHandler(player *player, password string) http.Handler {
	backend, _ := url.Parse(a.endpointURL())
	proxy := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(backend)
			if (p.Out.URL.Path == "/" || p.Out.URL.Path == "/selkies-core.js") && p.Out.Method == "GET" {
				p.Out.Header.Set("Accept-Encoding", "identity")
				p.Out.Header.Del("If-None-Match")
				p.Out.Header.Del("If-Modified-Since")
			}
			p.Out.Host = p.In.Host
			if platformName == "WINDOWS" {
				p.Out.SetBasicAuth("rbr", password)
			} else {
				p.Out.Header.Del("Authorization")
			}
			for k := range p.Out.Header {
				if strings.HasPrefix(strings.ToLower(k), "tailscale-") {
					p.Out.Header.Del(k)
				}
			}
			// Never forward the local display cookie to the browser service.
			p.Out.Header.Del("Cookie")
			for _, c := range p.In.Cookies() {
				if c.Name != localCookie {
					p.Out.AddCookie(c)
				}
			}
		},
		ModifyResponse: streamSensors,
		Transport:      a.backendTransport(),
		ErrorHandler:   func(w http.ResponseWriter, _ *http.Request, _ error) { w.WriteHeader(502) },
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/play/") && player != nil {
			player.ServeHTTP(w, r)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}
func (a *app) openGateway(password string) (func(), error) {
	token, err := randomSecret()
	if err != nil {
		return nil, err
	}
	l, err := net.Listen("tcp4", "127.0.0.1:18770")
	if err != nil {
		return nil, err
	}
	server := &http.Server{Handler: a.displayProxy(password, token, tailscalePeer), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	a.Lock()
	a.displayKey = token
	a.Unlock()
	go server.Serve(l)
	return func() { a.Lock(); a.displayKey = ""; a.Unlock(); server.Close() }, nil
}

// MIB_TCPTABLE_OWNER_PID consists of a count and 24-byte IPv4 rows.
func serviceConnection(b []byte, source uint16, pid uint32) bool {
	return pid != 0 && connectionOwner(b, source) == pid
}

func connectionOwner(b []byte, source uint16) uint32 {
	if len(b) < 4 {
		return 0
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n > (len(b)-4)/24 {
		return 0
	}
	for i := 0; i < n; i++ {
		row := b[4+i*24:]
		if binary.LittleEndian.Uint32(row) == 5 && binary.LittleEndian.Uint32(row[4:]) == 0x0100007f &&
			binary.BigEndian.Uint16(row[8:]) == source && binary.LittleEndian.Uint32(row[12:]) == 0x0100007f &&
			binary.BigEndian.Uint16(row[16:]) == 18770 {
			return binary.LittleEndian.Uint32(row[20:])
		}
	}
	return 0
}

// A name alone is never sufficient. The parent is obtained from the process
// snapshot and matched to the live service, not to an HTTP-supplied identity.
func serviceChild(service, owner, parent uint32, image string) bool {
	return service != 0 && owner != 0 && service != owner && parent == service && strings.EqualFold(image, "tailscaled.exe")
}
