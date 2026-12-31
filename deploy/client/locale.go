package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed en.json
var englishJSON string

//go:embed language.css
var languageCSS string

//go:embed locale.js
var localeJS string

//go:embed tailscale-guide.en.html
var englishGuide string

var english = func() map[string]string {
	var messages map[string]string
	if err := json.Unmarshal([]byte(englishJSON), &messages); err != nil {
		panic(err)
	}
	return messages
}()

func nativeText(s string) string {
	if !nativeJapanese() && english[s] != "" {
		return english[s]
	}
	return s
}

// Only ship the static catalog. Never interpolate session data into JS.
var localeScript = "'use strict';\nconst translations = " + englishJSON + ";\n" + localeJS + "\n"
