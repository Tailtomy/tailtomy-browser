package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBackupRecovery(t *testing.T) {
	dir := t.TempDir()
	p, err := openPlayer(dir)
	if err != nil {
		t.Fatal(err)
	}
	sample, _ := playFiles.ReadFile("play/sample.json")
	var pack1 pack
	if err := decodeJSON(sample, &pack1); err != nil {
		t.Fatal(err)
	}
	backup, err := p.change(request{Op: "import", Pack: pack1, URL: "https://raw.githubusercontent.com/test/data/main/demo.json", Auto: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(backup)
	var restored library
	if decodeJSON(b, &restored) != nil {
		t.Fatal("backup decoding")
	}
	empty, err := p.change(request{Op: "remove", ID: pack1.ID, Rev: backup.Rev})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.change(request{Op: "restore", Backup: restored, Rev: backup.Rev}); err == nil {
		t.Fatal("stale restore")
	}
	l, err := p.change(request{Op: "restore", Backup: restored, Rev: empty.Rev})
	if err != nil || l.Rev != empty.Rev+1 || len(l.Sources) != 1 || l.Sources[0].Auto {
		t.Fatal("restore", err)
	}
	for _, mutate := range []func(*library){
		func(v *library) { v.Schema++ },
		func(v *library) { v.Sources = nil },
		func(v *library) { v.Sources = append(v.Sources, v.Sources[0]) },
		func(v *library) { v.Personal = json.RawMessage("{}") },
		func(v *library) {
			v.Personal = json.RawMessage(`{"items":{"x":{"note":"` + strings.Repeat("a", maxLibrary) + `"}},"counts":{},"patch":{},"hide":{}}`)
		},
	} {
		v := backup
		mutate(&v)
		if _, err = p.change(request{Op: "restore", Backup: v, Rev: l.Rev}); err == nil {
			t.Fatal("invalid restore")
		}
	}
	p.close()
	p, err = openPlayer(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	got, err := p.load()
	before, _ := json.Marshal(l)
	after, _ := json.Marshal(got)
	if err != nil || string(before) != string(after) {
		t.Fatal("saved data changed")
	}
	for _, raw := range []string{strings.Replace(string(before), `"schema":1`, `"schema":2`, 1), `{"future":1,` + string(before[1:]), `{invalid`} {
		if _, err = p.db.Exec("UPDATE library SET data=? WHERE id=1", raw); err != nil {
			t.Fatal(err)
		}
		if _, err = p.change(request{Op: "restore", Backup: backup, Rev: l.Rev}); err == nil {
			t.Fatal("overwrote unsupported format")
		}
		var stored string
		if err = p.db.QueryRow("SELECT data FROM library WHERE id=1").Scan(&stored); err != nil || stored != raw {
			t.Fatal("modified unsupported data")
		}
	}
}
