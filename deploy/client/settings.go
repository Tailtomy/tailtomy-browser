package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

type settings struct {
	Width, Height, FPS, Mbps, Scale             int
	Codec, Encoding                             string
	Audio                                       bool
	AuthMode, UserID, StartURL                  string
	AutoStart, AutoShare, OpenDashboard, Online bool
	BrowserMode                                 string
	FixedResolution                             bool `json:",omitempty"`
}

var presets = []settings{
	{808, 1368, 30, 3, 100, "auto", "auto", true, "tailscale", "rbr", "", false, false, true, false, "kiosk", false},
	{1208, 2046, 60, 8, 100, "auto", "auto", true, "tailscale", "rbr", "", false, false, true, false, "kiosk", false},
	{1208, 2046, 60, 16, 100, "auto", "auto", true, "tailscale", "rbr", "", false, false, true, false, "kiosk", false},
}

var userPattern = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,64}$`)

func (s settings) valid() bool {
	return (s.BrowserMode == "kiosk" || s.BrowserMode == "fullscreen") &&
		(s.StartURL == "" || s.StartURL == "template" || webAddress(s.StartURL)) && (s.AuthMode == "password" || s.AuthMode == "tailscale") && userPattern.MatchString(s.UserID) && s.Width >= 320 && s.Width <= 3840 && s.Width%8 == 0 &&
		s.Height >= 320 && s.Height <= 3840 && s.Height%2 == 0 && s.Height*s.Width <= 3840*2160 &&
		(s.FPS == 15 || s.FPS == 30 || s.FPS == 45 || s.FPS == 60) &&
		s.Mbps >= 1 && s.Mbps <= 50 && s.Scale >= 50 && s.Scale <= 200 && s.Scale%5 == 0 &&
		(s.Codec == "auto" || s.Codec == "h264enc" || s.Codec == "vp9enc" || s.Codec == "av1enc") &&
		(s.Encoding == "cpu" || s.Encoding == "auto")
}
func (s settings) screen() string { return fmt.Sprintf("%dx%dx24", s.Width, s.Height) }

func decodeSettings(reader io.Reader) (settings, error) {
	s := settings{Codec: "auto", Encoding: "auto", Audio: true, AuthMode: "password", UserID: "rbr", OpenDashboard: true, BrowserMode: "kiosk"}
	d := json.NewDecoder(reader)
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF || !s.valid() {
		return settings{}, errors.New("invalid settings")
	}
	// Legacy single-codec settings restrict the receiver menu. Let Selkies negotiate.
	s.Codec = "auto"
	return s, nil
}

func (a *app) loadSettings(path string) {
	a.path = path
	a.saved = presets[1]
	if path != "" {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			return
		}
		if err == nil {
			s, e := decodeSettings(bytes.NewReader(data))
			if e == nil {
				a.saved = s
				return
			}
		}
	}
	a.saved.AuthMode = "password" // Never downgrade authentication on a read error.
	a.warning = "設定を読み込めなかったため標準を使用します。保存すると設定ファイルを作り直します。"
}

func writeSettings(w io.Writer, s settings) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}

func (s settings) automaticStart() bool { return s.AutoStart }

func (a *app) saveSettings(s settings) error {
	a.Lock()
	defer a.Unlock()
	if !s.valid() || a.path == "" {
		return errors.New("invalid settings or path")
	}
	dir := filepath.Dir(a.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "stream-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = writeSettings(f, s)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), a.path); err != nil {
		return err
	}
	a.saved = s
	a.warning = ""
	return nil
}
func (a *app) snapshot() settings {
	cfg, _ := a.sessionSettings(false)
	return cfg
}

func (a *app) sessionSettings(automatic bool) (settings, bool) {
	a.Lock()
	defer a.Unlock()
	value := a.saved
	if automatic && (!value.automaticStart() || !a.readyFor(value)) {
		return value, false
	}
	a.active = &value
	return value, true
}

type panelStatus struct {
	TS        tsSetup
	Dedicated bool
	view
	Saved           settings
	Active          *settings
	Presets         []settings
	Warning         string
	CredentialReady bool
	PC              *pcReport `json:",omitempty"`
}

func (a *app) status() panelStatus {
	a.Lock()
	defer a.Unlock()
	return panelStatus{a.ts, dedicatedSocket() != "", a.v, a.saved, a.active, presets, a.warning, a.readyFor(a.saved), a.pc}
}
