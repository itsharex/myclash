package app

import (
	"net"
	"strings"
	"time"
)

// 断网检测不猜：直接问操作系统——WinINet 的联网状态 + 有没有一块已连接的非
// 回环网卡。两者都说有网，才认为在线；系统说在线但出不去时，再补一次 TCP
// 复核（上游断掉的情况）。密度启发式已删除：高负载时它会误判。

var netProbeTargets = []string{"223.5.5.5:53", "1.1.1.1:53"}

// probeOnline 用一次 TCP 握手判断"真的能出去"。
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

// setOffline 切换离线状态：进入离线时立刻取消日志流订阅——不订阅就没有解析、
// 没有分配、没有写盘，比任何限流都彻底。恢复后主循环会重新订阅。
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

// startNetWatch 退避探测：在线 15 秒一次；离线后 2s→4s→8s→…→30s，恢复即复位。
func (a *App) startNetWatch() {
	go func() {
		const maxDelay = 30 * time.Second
		// 在线时 5 秒查一次：系统调用很便宜，断网能被很快发现。
		delay := 5 * time.Second
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-time.After(delay):
			}
			backoff := func() {
				delay *= 2
				if delay < 2*time.Second {
					delay = 2 * time.Second
				}
				if delay > maxDelay {
					delay = maxDelay
				}
			}
			if systemOffline() {
				a.setOffline(true)
				backoff()
				continue
			}
			if probeOnline() {
				a.setOffline(false)
				delay = 5 * time.Second
				continue
			}
			a.setOffline(true)
			backoff()
		}
	}()
}
