package app

import (
	"net"
	"syscall"
	"unsafe"
)

// InternetGetConnectedState 由 WinINet 提供：它反映系统自己的联网判断（NCSI），
// 比任何自造启发式都可靠。
var (
	wininet                       = syscall.NewLazyDLL("wininet.dll")
	procInternetGetConnectedState = wininet.NewProc("InternetGetConnectedState")
)

// systemOffline 问操作系统：没有联网，或者一块已连接的非回环网卡都没有。
func systemOffline() bool {
	var flags uint32
	ok, _, _ := procInternetGetConnectedState.Call(uintptr(unsafe.Pointer(&flags)), 0)
	if ok == 0 {
		return true
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err == nil && len(addrs) > 0 {
			return false
		}
	}
	return true
}
