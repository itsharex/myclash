package app

import (
	"net"
	"strings"
	"time"
)

// 断网检测以操作系统为准：WinINet 的联网状态 + 网卡是否 up。这是最及时、最
// 省事的状态源，也是唯一的主判据；TCP 复核只在"系统说在线、但我们已判定离线"
// 时用来确认真的恢复了。

var netProbeTargets = []string{"223.5.5.5:53", "1.1.1.1:53"}

func probeOnline() bool {
	for _, target := range netProbeTargets {
		conn, err := net.DialTimeout("tcp", target, 2*time.Second)
		if err == nil {
			_ = conn.Close()
			return true
		}
	}
	return false
}

// setOffline 切换离线状态：离线时立刻取消日志流订阅——不订阅就没有解析、没有
// 分配、没有写盘。恢复后主循环重新订阅。
func (a *App) setOffline(offline bool) {
	if a.offline.Swap(offline) == offline {
		return
	}
	if offline {
		a.logStreamMu.Lock()
		stop := a.logStreamStop
		a.logStreamStop = nil
		a.logStreamMu.Unlock()
		if stop != nil {
			stop()
		}
		a.writeLogFile(coreEntry("warning", "网络已断开：暂停内核日志流，恢复后自动继续"))
	} else {
		a.writeLogFile(coreEntry("info", "网络已恢复，重新订阅内核日志"))
	}
	a.invalidate()
}

// isNetNoise 判断一条内核日志是不是拨号噪音（离线期间直接丢弃）。
func isNetNoise(payload string) bool {
	switch {
	case strings.Contains(payload, "dial tcp"), strings.Contains(payload, "dial udp"),
		strings.Contains(payload, "connectex"), strings.Contains(payload, "no such host"),
		strings.Contains(payload, "i/o timeout"), strings.Contains(payload, "network is unreachable"),
		strings.Contains(payload, "unreachable network"), strings.Contains(payload, "connection refused"):
		return true
	}
	return false
}

// startNetWatch 每 3 秒问一次系统状态；系统是权威判据，不做密度猜测。
func (a *App) startNetWatch() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		lastProbe := time.Time{}
		for {
			select {
			case <-a.ctx.Done():
				return
			case now := <-ticker.C:
				if systemOffline() {
					a.setOffline(true)
					continue
				}
				// 系统说在线：已离线时做一次复核，确认真的能出去就恢复；
				// 在线时每 30 秒做一次抽样，兜住"网卡在、上游断"的情况。
				if a.offline.Load() {
					if probeOnline() {
						a.setOffline(false)
					}
					lastProbe = now
					continue
				}
				if now.Sub(lastProbe) >= 60*time.Second {
					lastProbe = now
					if !probeOnline() {
						a.setOffline(true)
					}
				}
			}
		}
	}()
}
