package main

import (
	"net/netip"
	"syscall"
	"unsafe"
)

// Query the service rather than trusting a process name or an HTTP header.
func servicePID() uint32 {
	dll := syscall.NewLazyDLL("advapi32.dll")
	closeHandle := dll.NewProc("CloseServiceHandle")
	scm, _, _ := dll.NewProc("OpenSCManagerW").Call(0, 0, 1)
	if scm == 0 {
		return 0
	}
	defer closeHandle.Call(scm)
	svc, _, _ := dll.NewProc("OpenServiceW").Call(scm, uintptr(unsafe.Pointer(wide("Tailscale"))), 4)
	if svc == 0 {
		return 0
	}
	defer closeHandle.Call(svc)
	var status [9]uint32 // SERVICE_STATUS_PROCESS
	var size uint32
	ok, _, _ := dll.NewProc("QueryServiceStatusEx").Call(svc, 0, uintptr(unsafe.Pointer(&status[0])), unsafe.Sizeof(status), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || status[1] != 4 {
		return 0
	}
	return status[7]
}

func tailscalePeer(remote string) bool {
	addr, err := netip.ParseAddrPort(remote)
	if err != nil || addr.Addr().String() != "127.0.0.1" {
		return false
	}
	pid := servicePID()
	if pid == 0 {
		return false
	}
	owner := peerOwner(addr.Port())
	if owner == pid {
		return true
	}
	if owner == 0 {
		return false
	}
	// Windows Tailscale runs the network stack in a direct /subproc child.
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e := syscall.Process32First(snapshot, &entry); e == nil; e = syscall.Process32Next(snapshot, &entry) {
		if entry.ProcessID == owner {
			return serviceChild(pid, owner, entry.ParentProcessID, syscall.UTF16ToString(entry.ExeFile[:])) && servicePID() == pid && peerOwner(addr.Port()) == owner
		}
	}
	return false
}
func peerOwner(port uint16) uint32 {
	table := syscall.NewLazyDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")
	size := uint32(65536)
	for tries := 0; tries < 3 && size <= 16<<20; tries++ {
		b := make([]byte, size)
		result, _, _ := table.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&size)), 0, syscall.AF_INET, 5, 0)
		if result == 122 {
			continue
		}
		if result != 0 || len(b) < 4 {
			return 0
		}
		return connectionOwner(b, port)
	}
	return 0
}
