//go:build !windows

package app

import "net"

// systemOffline 在非 Windows 上只看网卡状态：没有已连接的非回环网卡即离线。
func systemOffline() bool {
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
