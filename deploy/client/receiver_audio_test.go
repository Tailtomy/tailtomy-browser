package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAudioReceiverIntegration(t *testing.T) {
	const bundle = "async function Ae(){if(I!==`primary`)console.log(`Secondary display: Audio pipeline initialization skipped.`)};i(`audio`)&&(!n(`audio_on_start`,!0)||fi());et.add(`audio`),j!==n&&(j=n,r=n?`START_AUDIO`:`STOP_AUDIO`)"
	for _, src := range []string{bundle, bundle + bundle, bundle[:len(bundle)-5]} {
		r := &http.Response{Request: httptest.NewRequest("GET", "/selkies-core.js", nil), StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(src))}
		if err := streamSensors(r); err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || int64(len(data)) != r.ContentLength {
			t.Fatal("invalid script response")
		}
		if src != bundle {
			if string(data) != src {
				t.Fatal("partially patched unknown version")
			}
			continue
		}
		for _, token := range []string{"tailtomy.receiveAudio.v1", "tailtomy.receiveAudio.v2.", "localStorage.setItem(tailtomyAudioKey,", "if(!tailtomyReceiveAudio)return true", "tailtomySetAudio(n)", "!tailtomyReceiveAudio||!n"} {
			if !strings.Contains(string(data), token) {
				t.Fatal(token)
			}
		}
	}
}
