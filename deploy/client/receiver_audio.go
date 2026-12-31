package main

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
)

// The two builds pin Selkies 2.3.1. Its WebSocket client opens the audio
// session even with audio_on_start=false. Delay that initializer as well as
// START_AUDIO, and save only explicit pipeline controls, not disconnects.
// Keep the original bundle intact if the upstream integration points change.
func receiverAudio(src []byte) []byte {
	const init = "async function Ae(){if(I!==`primary`)console.log(`Secondary display: Audio pipeline initialization skipped.`)"
	const start = "i(`audio`)&&(!n(`audio_on_start`,!0)||fi())"
	const toggle = "et.add(`audio`),j!==n&&(j=n,r=n?`START_AUDIO`:`STOP_AUDIO`"
	for _, marker := range []string{init, start, toggle} {
		if bytes.Count(src, []byte(marker)) != 1 {
			return src
		}
	}
	const prefs = `
let tailtomyReceiveAudio = true, tailtomyStartAudio;
// The receiver lives at / for main and /s/<id>/ for additional profiles.
const tailtomyAudioProfile = location.pathname.match(/^\/s\/([a-f0-9]{16})\//)?.[1] || "main";
const tailtomyAudioKey = "tailtomy.receiveAudio.v2." + tailtomyAudioProfile;
try {
  // Read the old shared preference only as a fallback. Never overwrite it.
  const value = localStorage.getItem(tailtomyAudioKey) ?? localStorage.getItem("tailtomy.receiveAudio.v1");
  tailtomyReceiveAudio = value !== "off";
} catch {}
function tailtomySetAudio(enabled) {
  tailtomyReceiveAudio = enabled;
  try { localStorage.setItem(tailtomyAudioKey, enabled ? "on" : "off"); } catch {}
  if (enabled && tailtomyStartAudio) void tailtomyStartAudio();
}
`
	src = bytes.Replace(src, []byte(init), []byte("async function Ae(){tailtomyStartAudio=Ae;if(!tailtomyReceiveAudio)return true;"+init[len("async function Ae(){"):]), 1)
	src = bytes.Replace(src, []byte(start), []byte("i(`audio`)&&(!tailtomyReceiveAudio||!n(`audio_on_start`,!0)||fi())"), 1)
	src = bytes.Replace(src, []byte(toggle), []byte("et.add(`audio`),j!==n&&(j=n,tailtomySetAudio(n),r=n?`START_AUDIO`:`STOP_AUDIO`"), 1)
	return append([]byte(prefs), src...)
}

func receiverScript(r *http.Response) error {
	if r.StatusCode != http.StatusOK || r.Request.Method != "GET" {
		return nil
	}
	if enc := r.Header.Get("Content-Encoding"); enc != "" && enc != "identity" {
		return nil
	}
	defer r.Body.Close()
	src, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	script := receiverAudio(src)
	r.Body = io.NopCloser(bytes.NewReader(script))
	r.ContentLength = int64(len(script))
	r.Header.Set("Content-Length", strconv.Itoa(len(script)))
	r.Header.Set("Cache-Control", "no-store")
	r.Header.Del("ETag")
	r.Header.Del("Last-Modified")
	return nil
}
