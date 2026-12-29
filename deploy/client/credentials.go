package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

var errCredential = errors.New("invalid or missing credentials")

// Fixed parameters per version. Never let a file select arbitrary memory costs.
type credential struct {
	Version    int
	UserID     string
	Salt, Hash []byte
}

func derive(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 1, 32)
}
func credentialPath(path string) string { return filepath.Join(filepath.Dir(path), "credentials.json") }
func readCredential(path, user string) (*credential, error) {
	if path == "" {
		return nil, errCredential
	}
	f, e := os.Open(credentialPath(path))
	if e != nil {
		return nil, errCredential
	}
	defer f.Close()
	var c credential
	d := json.NewDecoder(io.LimitReader(f, 4096))
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.Version != 1 || user != c.UserID || !userPattern.MatchString(user) || len(c.Salt) != 16 || len(c.Hash) != 32 {
		return nil, errCredential
	}
	return &c, nil
}
func privateWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".private-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = restrictFile(f.Name()); e == nil {
		_, e = f.Write(data)
	}
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func saveCredential(path, user, password string) error {
	if path == "" || !userPattern.MatchString(user) || !validPassword("password", password) {
		return errCredential
	}
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return e
	}
	data, e := json.Marshal(credential{1, user, salt, derive(password, salt)})
	if e != nil {
		return e
	}
	return privateWrite(credentialPath(path), data)
}

// Bound concurrent and repeated expensive attempts on the gateway.
type verifier struct {
	mu   sync.Mutex
	next time.Time
	cred *credential
}

func (v *verifier) check(user, password string) bool {
	if v.cred == nil || !validPassword("password", password) || !v.mu.TryLock() {
		return false
	}
	defer v.mu.Unlock()
	if time.Now().Before(v.next) {
		return false
	}
	ok := subtle.ConstantTimeCompare(derive(password, v.cred.Salt), v.cred.Hash) == 1 && user == v.cred.UserID
	if !ok {
		v.next = time.Now().Add(time.Second)
	}
	return ok
}

// All saving paths use the same validation. The password never enters stream.json.
func (a *app) configure(s settings, password, repeat string) error {
	if !s.valid() || password != repeat || (s.AuthMode != "password" && password != "") {
		return errCredential
	}
	if password != "" {
		if err := saveCredential(a.path, s.UserID, password); err != nil {
			return err
		}
	} else if s.AuthMode == "password" {
		if _, err := readCredential(a.path, s.UserID); err != nil {
			return err
		}
	}
	return a.saveSettings(s)
}
func (a *app) readyFor(s settings) bool {
	if s.AuthMode == "tailscale" {
		return true
	}
	_, err := readCredential(a.path, s.UserID)
	return err == nil
}
