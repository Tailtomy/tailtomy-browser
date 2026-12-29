package main

import (
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"strings"
	"time"
)

// Query only the relevant facts, without elevation or a PowerShell profile.
const pcScript = `
$ErrorActionPreference='SilentlyContinue'
$os=Get-CimInstance Win32_OperatingSystem
$pc=Get-CimInstance Win32_ComputerSystem
$cpu=Get-CimInstance Win32_Processor | Select-Object -First 1
$disk=[System.IO.DriveInfo]::new([System.IO.Path]::GetPathRoot($env:LOCALAPPDATA))
@{
 Build=[int]$os.BuildNumber
 Product=[int]$os.ProductType
 Arch=[int]$cpu.Architecture
 RAM=[int]($pc.TotalPhysicalMemory / 1MB)
 Free=[int]($disk.AvailableFreeSpace / 1MB)
 Hypervisor=$pc.HypervisorPresent
 Firmware=$cpu.VirtualizationFirmwareEnabled
 Pending=((Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending') -or (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired'))
} | ConvertTo-Json -Compress`

func probe(c *exec.Cmd, limit time.Duration) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	p := exec.CommandContext(ctx, c.Path, c.Args[1:]...)
	hide(p)
	p.WaitDelay = time.Second
	out, err := p.Output()
	if err != nil {
		return "", false
	}
	return wslText(string(out)), true
}
func inspectPC() pcFacts {
	var f pcFacts
	ps := psPath()
	if data, ok := probe(cmd(ps, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", pcScript), 10*time.Second); ok {
		if json.Unmarshal([]byte(data), &f) != nil {
			f = pcFacts{}
		}
	}
	list, ok := probe(cmd(wslPath(), "--list", "--verbose"), 10*time.Second)
	f.Listed = ok
	activeDistro = legacyUbuntu
	f.Ubuntu = ubuntuVersion(list)
	if selectPrivate(&f, list) {
		activeDistro = privateUbuntu
	}
	if f.Conflict {
		return f
	}
	if f.Ubuntu == "" {
		version, responded := probe(cmd(wslPath(), "--version"), 6*time.Second)
		f.WSL = responded || ok
		f.WSLVersion = wslPackageVersion(version)
		if !ok && f.WSL {
			if names, success := probe(cmd(wslPath(), "--list", "--quiet"), 6*time.Second); success {
				f.Listed = true
				f.Ubuntu = ubuntuVersion(names)
				if distroVersion(names, privateUbuntu) != "" && f.Ubuntu == "" {
					f.Conflict = true
					return f
				}
			}
		}
	}
	if f.Ubuntu == "" && f.WSL {
		if !f.Listed {
			// Some WSL builds return failure when no distributions are registered.
			empty, _ := probe(cmd(ps, "-NoProfile", "-NonInteractive", "-Command", emptyLxss), 5*time.Second)
			f.Listed = empty == "empty"
		}
	}
	if f.Dedicated && f.Ubuntu == "2" {
		if !checkPrivate(25 * time.Second) {
			f.Conflict = true
			return f
		}
	}
	if f.Ubuntu == "2" {
		f.User, _ = probe(wsl(false, "/usr/bin/id", "-un"), 25*time.Second)
		if f.validUser() {
			_, f.GPU = probe(wsl(false, "/usr/bin/test", "-c", "/dev/dxg"), 5*time.Second)
			f.Packages, f.PackagesOK = probe(wsl(false, "/bin/sh", "-ec", "RBR_MODE=check\n"+dependencies), 15*time.Second)
			_, names, _ := strings.Cut(dependencies, "for pkg in ")
			names, _, _ = strings.Cut(names, "; do")
			for _, pkg := range strings.Fields(f.Packages) {
				if !strings.Contains(" "+names+" google-chrome-stable ", " "+pkg+" ") {
					f.Packages, f.PackagesOK = "", false
					break
				}
			}
		}
	}
	var blocked []string
	for _, port := range []string{"18768", "18770"} {
		l, err := net.Listen("tcp4", "127.0.0.1:"+port)
		if err != nil {
			blocked = append(blocked, port)
		} else {
			l.Close()
		}
	}
	f.Ports = strings.Join(blocked, " / ")
	return f
}

func (a *app) prepareHost() (string, bool) {
	return a.setupPC(inspectPC, func() error {
		return wsl(true, "RBR_MODE=install", "/bin/sh", "-ec", dependencies).Run()
	}, provisionPC)
}
