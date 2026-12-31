package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

var updateFailed = errors.New("update failed")

func installDir() (string, error) {
	exe, e := os.Executable()
	if e != nil || !slices.Contains(binaries(runtime.GOOS), filepath.Base(exe)) {
		return "", updateFailed
	}
	return filepath.Dir(exe), nil
}

// The backup and the new files reside on the same filesystem as the installation.
// Reverse a partial Windows pair replacement in reverse order.
func replaceBinaries(dir, stage, backup string, names []string, finish func() error) error {
	var moved []string
	rollback := func(cause error) error {
		for _, n := range slices.Backward(moved) {
			dst := filepath.Join(dir, n)
			if _, e := os.Lstat(dst); e == nil {
				if e = os.Rename(dst, filepath.Join(stage, n)); e != nil {
					cause = errors.Join(cause, e)
					continue
				}
			}
			cause = errors.Join(cause, os.Rename(filepath.Join(backup, n), dst))
		}
		return cause
	}
	for _, n := range names {
		dst := filepath.Join(dir, n)
		info, e := os.Lstat(dst)
		if e != nil || !info.Mode().IsRegular() || info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
			return rollback(updateFailed)
		}
		if e = os.Rename(dst, filepath.Join(backup, n)); e != nil {
			return rollback(e)
		}
		moved = append(moved, n)
		if e = os.Rename(filepath.Join(stage, n), dst); e != nil {
			return rollback(e)
		}
	}
	if e := finish(); e != nil {
		return rollback(e)
	}
	return nil
}
func installUpdate(ctx context.Context, c *http.Client, p updatePlan, dir string, finish func() error) error {
	if p.Latest == currentVersion || p.asset.Name != packageName(p.Latest, runtime.GOOS) {
		return invalidRelease
	}
	lock := filepath.Join(dir, ".tailtomy-update")
	if e := os.Mkdir(lock, 0700); e != nil {
		return e
	}
	defer os.RemoveAll(lock)
	url := "https://github.com/" + upstream + "/releases/download/" + p.Latest + "/" + p.asset.Name
	b, e := releaseGet(ctx, c, url, p.asset.Size)
	if e != nil {
		return e
	}
	if e = unpackUpdate(b, p, runtime.GOOS, lock); e != nil {
		return e
	}
	for _, name := range binaries(runtime.GOOS) {
		probe, cancel := context.WithTimeout(ctx, 8*time.Second)
		child := exec.CommandContext(probe, filepath.Join(lock, name), "--update-version")
		hide(child)
		out, err := child.Output()
		cancel()
		if err != nil || strings.TrimSpace(string(out)) != p.Latest {
			return invalidRelease
		}
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	backup, e := os.MkdirTemp(dir, "tailtomy-backup-"+currentVersion+"-")
	if e != nil {
		return e
	}
	e = replaceBinaries(dir, lock, backup, binaries(runtime.GOOS), finish)
	if e != nil {
		os.Remove(backup)
	} // Only remove an empty directory. Never discard an unrestored binary.
	return e
}

// A GUI successor must identify itself before the old host accepts an exit.
// stdin carries only a one-byte commit signal, never panel or control keys.
func updateChild() bool {
	if len(os.Args) == 2 && os.Args[1] == "--update-version" {
		fmt.Println(currentVersion)
		return true
	}
	if len(os.Args) < 2 || os.Args[1] != "--after-update" {
		return false
	}
	fmt.Fprintln(os.Stdout, currentVersion)
	// The predecessor closes the handshake pipe. Later launcher messages must not trigger SIGPIPE.
	os.Stdout.Close()
	os.Stdout = os.Stderr
	var b [1]byte
	if _, e := io.ReadFull(os.Stdin, b[:]); e != nil || b[0] != 1 {
		return true
	}
	os.Args = append(os.Args[:1], os.Args[2:]...)
	d, e := os.UserConfigDir()
	if e != nil {
		return true
	}
	for range 600 {
		if _, e = os.Stat(filepath.Join(d, configDir, "control.key")); os.IsNotExist(e) {
			time.Sleep(600 * time.Millisecond)
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
	return true
}
func (a *app) finishUpdate(dir, tag string) error {
	if a.terminal == nil {
		args := []string{"--after-update"}
		for i, arg := range os.Args[1:] {
			if (arg == "--gpu" || arg == "-gpu") && i+2 < len(os.Args) {
				arg += "=" + os.Args[i+2]
			}
			if restartOption.MatchString(arg) {
				args = append(args, arg)
			}
		}
		cmd := exec.Command(filepath.Join(dir, binaries(runtime.GOOS)[0]), args...)
		detach(cmd)
		in, e := cmd.StdinPipe()
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := cmd.StdoutPipe()
		if e != nil {
			return e
		}
		defer out.Close()
		if e = cmd.Start(); e != nil {
			return e
		}
		ready := make(chan bool, 1)
		go func() {
			var v string
			_, err := fmt.Fscan(io.LimitReader(out, 64), &v)
			ready <- err == nil && v == tag
		}()
		committed := false
		defer func() {
			if !committed {
				cmd.Process.Kill()
				cmd.Wait()
			} else {
				go cmd.Wait()
			}
		}()
		select {
		case ok := <-ready:
			if !ok {
				return updateFailed
			}
		case <-time.After(8 * time.Second):
			return updateFailed
		}
		select {
		case a.actions <- action{Op: "exit"}:
			_, e = in.Write([]byte{1})
			committed = e == nil
			return e
		case <-time.After(2 * time.Second):
			return updateFailed
		}
	}
	select {
	case a.actions <- action{Op: "exit"}:
		return nil
	case <-time.After(2 * time.Second):
		return updateFailed
	}
}

func (a *app) updateRequest(w http.ResponseWriter, r *http.Request, apply bool) {
	if !a.configuring.TryLock() {
		w.WriteHeader(409)
		return
	}
	defer a.configuring.Unlock()
	if a.needsConsent() || a.controlKey == "" {
		w.WriteHeader(403)
		return
	}
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(210 * time.Second))
	var request struct{ Latest, Digest string }
	if apply && (json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&request) != nil || versionOrder(request.Latest) == nil) {
		w.WriteHeader(400)
		return
	}
	c := githubClient()
	p, e := findUpdate(r.Context(), c)
	if e != nil {
		w.WriteHeader(502)
		return
	}
	if apply {
		dir, err := installDir()
		if err != nil || request.Latest != p.Latest || request.Digest != p.Digest || p.Latest == p.Current || !slices.Contains([]string{"setup", "local", "shared", "waiting", "error"}, a.current().State) {
			w.WriteHeader(409)
			return
		}
		if installUpdate(r.Context(), c, p, dir, func() error { return a.finishUpdate(dir, p.Latest) }) != nil {
			w.WriteHeader(503)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
func updateCLI(args []string) error {
	if !slices.Equal(args, []string{"check"}) && !slices.Equal(args, []string{"apply", "--yes"}) {
		return errors.New(msg("update check | update apply --yes （全配信を終了します）", "update check | update apply --yes (ends all streams)"))
	}
	ctx := context.Background()
	c := githubClient()
	p, err := findUpdate(ctx, c)
	if err != nil {
		return errors.New(msg("GitHubの更新情報を確認できません。", "Cannot verify GitHub release metadata."))
	}
	fmt.Println(msg("現在", "Current"), p.Current)
	if p.Latest == p.Current {
		fmt.Println(msg("適用できる更新はありません。", "No newer release available."))
		return nil
	}
	fmt.Println(msg("更新あり", "Available"), p.Latest, "https://github.com/"+upstream+"/releases/tag/"+p.Latest)
	if args[0] == "check" {
		return nil
	}
	dir, e := installDir()
	if e != nil {
		return e
	}
	root, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	key, e := os.ReadFile(filepath.Join(root, configDir, "control.key"))
	if e == nil {
		target, err := control(string(key), "update-dir")
		if err != nil || target != dir {
			return errors.New(msg("起動中のアプリと同じフォルダーで実行してください。", "Use the running app's installation folder."))
		}
		data, _ := json.Marshal(p)
		if _, err = controlBody(string(key), "update-apply", strings.NewReader(string(data))); err != nil {
			return updateFailed
		}
	} else if os.IsNotExist(e) {
		l, err := net.Listen("tcp", host)
		if err != nil {
			return updateFailed
		}
		defer l.Close()
		if installUpdate(ctx, c, p, dir, func() error { return nil }) != nil {
			return updateFailed
		}
	} else {
		return updateFailed
	}
	fmt.Println(msg("更新しました。コンソール起動の場合は再度 start を実行してください。", "Updated. For console mode, run start again."), p.Latest)
	return nil
}
