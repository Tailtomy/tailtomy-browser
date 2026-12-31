package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const profileUsage = `profile list
profile add NAME [--auto on|off] [--offline on|off]
profile edit ID [--name NAME] [--auto on|off] [--offline on|off]
profile start ID
profile stop ID
profile delete ID --yes`

type profileCommand struct {
	op, id  string
	options map[string]string
}

func parseProfile(args []string) (profileCommand, error) {
	var c profileCommand
	bad := errors.New(profileUsage)
	if len(args) == 0 {
		return c, bad
	}
	c.op, args = args[0], args[1:]
	c.options = map[string]string{}
	switch c.op {
	case "list":
		if len(args) != 0 {
			return c, bad
		}
		return c, nil
	case "add":
		if len(args) == 0 || strings.HasPrefix(args[0], "--") {
			return c, bad
		}
		args = append([]string{"--name"}, args...)
	case "edit", "start", "stop", "delete":
		if len(args) == 0 || !screenID.MatchString(args[0]) {
			return c, bad
		}
		c.id, args = args[0], args[1:]
		if c.op == "delete" {
			if len(args) != 1 || args[0] != "--yes" {
				return c, bad
			}
			return c, nil
		}
		if c.op != "edit" {
			if len(args) != 0 {
				return c, bad
			}
			return c, nil
		}
	default:
		return c, bad
	}
	if len(args) == 0 || len(args)%2 != 0 {
		return c, bad
	}
	for len(args) > 0 {
		k, v := args[0], args[1]
		args = args[2:]
		if _, exists := c.options[k]; exists {
			return c, bad
		}
		switch k {
		case "--name":
			v = strings.TrimSpace(v)
			if v == "" || !utf8.ValidString(v) || utf8.RuneCountInString(v) > 48 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
				return c, bad
			}
		case "--auto", "--offline":
			if v != "on" && v != "off" {
				return c, bad
			}
		default:
			return c, bad
		}
		c.options[k] = v
	}
	return c, nil
}

// Validate the command on both sides. Profile names never become paths.
func (a *app) profileControl(w http.ResponseWriter, r *http.Request) {
	var args []string
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || json.Unmarshal(data, &args) != nil {
		w.WriteHeader(400)
		return
	}
	c, err := parseProfile(args)
	if err != nil {
		w.WriteHeader(400)
		return
	}
	a.Lock()
	f := a.fleet
	state := a.v.State
	a.Unlock()
	if f == nil || a.needsConsent() || (state != "local" && state != "shared" && state != "waiting") {
		w.WriteHeader(409)
		return
	}
	f.Lock()
	if f.closing {
		f.Unlock()
		w.WriteHeader(409)
		return
	}
	if c.op == "list" {
		rows := f.rowsLocked()
		f.Unlock()
		fmt.Fprintln(w, "ID\tSTATE\tAUTO\tOFFLINE\tNAME")
		for _, v := range rows {
			state := v.State
			if state == "stopped" && v.Error != "" {
				state = "failed"
			}
			fmt.Fprintf(w, "%s\t%s\t%t\t%t\t%s\n", v.ID, state, v.Auto, v.Offline, strconv.Quote(v.Name))
		}
		return
	}
	id, err := f.applyProfileLocked(c)
	f.Unlock()
	if err != nil {
		w.WriteHeader(409)
		return
	}
	fmt.Fprintln(w, id)
}

func (f *screenFleet) applyProfileLocked(c profileCommand) (string, error) {
	s := screenSpec{Auto: true}
	if c.op != "add" {
		i := slices.IndexFunc(f.specs, func(v screenSpec) bool { return v.ID == c.id })
		if i < 0 {
			return "", os.ErrNotExist
		}
		s = f.specs[i]
	}
	if v, ok := c.options["--name"]; ok {
		s.Name = v
	}
	if v, ok := c.options["--auto"]; ok {
		s.Auto = v == "on"
	}
	if v, ok := c.options["--offline"]; ok {
		s.Offline = v == "on"
	}
	if err := f.changeLocked(c.op, s); err != nil {
		return "", err
	}
	if c.op == "add" {
		return f.specs[len(f.specs)-1].ID, nil
	}
	return c.id, nil
}

func profileCLI(args []string) error {
	if len(args) == 0 || len(args) == 1 && (args[0] == "help" || args[0] == "--help") {
		fmt.Println(profileUsage)
		fmt.Println(msg("起動中のPCで実行。追加時は自動起動オン、時計限定オフ。削除は停止済みの登録のみで、保存データは残ります。", "Run on the host while streaming. New profiles start automatically unless --auto off. Use --offline on for clock only. Delete removes a stopped registration, keeping its data."))
		return nil
	}
	if _, err := parseProfile(args); err != nil {
		return err
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	key, err := os.ReadFile(controlFile(filepath.Join(dir, configDir, "stream.json")))
	if err != nil || len(key) != 64 {
		return errors.New(msg("同じユーザーで配信を開始してください。", "Start streaming as the same OS user."))
	}
	data, err := json.Marshal(args)
	if err != nil {
		return err
	}
	out, err := controlBody(string(key), "profile", bytes.NewReader(data))
	if err != nil {
		return errors.New(msg("操作できません。配信状態、ID、名前の重複を確認してください。削除には停止済みで他に登録が必要です。", "Check stream status, ID and duplicate names. Only a stopped profile with another registration can be removed."))
	}
	fmt.Print(out)
	return nil
}
