package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

//go:embed reader.py
var readerPython string

//go:embed tab-reader.crx
var readerCRX []byte

//go:embed tab-reader.id
var readerID string

//go:embed tab-reader/manifest.json
var readerPackage []byte

func readerManifest(path string) string {
	var meta struct{ Version string }
	if json.Unmarshal(readerPackage, &meta) != nil || meta.Version == "" {
		panic("invalid embedded reader manifest")
	}
	b, _ := json.Marshal(map[string]string{"external_crx": path, "external_version": meta.Version})
	return string(b)
}

var displayAddress = regexp.MustCompile(`^(?:[a-zA-Z0-9._-]{1,253}|\[[a-fA-F0-9:]+\])$`)

type tabResponse struct {
	ID     string
	URL    *string
	Opened bool
}
type tabReader struct {
	replies chan tabResponse
	busy    chan struct{}
}

func newReader() *tabReader { return &tabReader{make(chan tabResponse, 4), make(chan struct{}, 1)} }
func (t *tabReader) receive(line string) {
	var x tabResponse
	if len(line) > 32768 || json.Unmarshal([]byte(strings.TrimPrefix(line, "TAB ")), &x) != nil {
		return
	}
	select {
	case t.replies <- x:
	default:
	}
}
func (t *tabReader) current(ctx context.Context, send func(string) error) (string, error) {
	return t.exchange(ctx, false, send)
}
func (t *tabReader) exchange(ctx context.Context, opening bool, send func(string) error) (string, error) {
	return t.read(ctx, opening, send, webAddress)
}
func (t *tabReader) read(ctx context.Context, opening bool, send func(string) error, allowed func(string) bool) (string, error) {
	unavailable := errors.New("ブラウザと接続できません。少し待ってからもう一度お試しください。")
	select {
	case t.busy <- struct{}{}:
		defer func() { <-t.busy }()
	default:
		return "", errors.New("ブラウザの処理中です。少し待ってください。")
	}
	id, err := randomSecret()
	if err != nil || send(id) != nil {
		return "", unavailable
	}
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case x := <-t.replies:
			if x.ID != id {
				continue
			}
			if opening {
				if !x.Opened {
					return "", unavailable
				}
				return "", nil
			}
			if x.URL == nil {
				return "", unavailable
			}
			if !allowed(*x.URL) {
				return "", errors.New("現在のURLを取得できません。ユーザー名・パスワードを含まないHTTP・HTTPSのページでお試しください（4096文字まで）。")
			}
			return *x.URL, nil
		case <-ctx.Done():
			return "", unavailable
		case <-timeout.C:
			return "", unavailable
		}
	}
}
