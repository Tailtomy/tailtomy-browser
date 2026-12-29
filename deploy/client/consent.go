package main

import (
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed consent.html
var consentTemplate string

var consentHTML = withLogo(consentTemplate)

//go:embed consent.js
var consentJS string

// Bump when the policy changes, independently of the application version.
const policyVersion = "3"

func (a *app) initConsent() {
	a.accepted = make(chan struct{})
	a.refreshConsent()
}
func consentSaved(path string) bool {
	if path == "" {
		return false
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "consent.txt"))
	return err == nil && string(data) == policyVersion
}
func (a *app) refreshConsent() {
	a.Lock()
	defer a.Unlock()
	if a.needsConsent() && consentSaved(a.path) {
		close(a.accepted)
	}
}

func (a *app) needsConsent() bool {
	if a.accepted == nil {
		return false
	}
	select {
	case <-a.accepted:
		return false
	default:
		return true
	}
}

func (a *app) acceptPolicy() error {
	a.Lock()
	defer a.Unlock()
	if !a.needsConsent() {
		return nil
	}
	if a.path == "" {
		return os.ErrInvalid
	}
	if err := privateWrite(filepath.Join(filepath.Dir(a.path), "consent.txt"), []byte(policyVersion)); err != nil {
		return err
	}
	close(a.accepted)
	return nil
}

func (a *app) consentRequest(w http.ResponseWriter, r *http.Request) {
	var decision struct {
		Version string
		Accept  *bool
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256))
	if err != nil || json.Unmarshal(data, &decision) != nil || decision.Version != policyVersion || decision.Accept == nil {
		w.WriteHeader(400)
		return
	}
	if !*decision.Accept {
		select {
		case a.actions <- action{Op: "exit"}:
			w.WriteHeader(202)
		case <-a.done:
			w.WriteHeader(409)
		}
		return
	}
	if a.acceptPolicy() != nil {
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}
