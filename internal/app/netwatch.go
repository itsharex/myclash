package app

import (
	"net"
	"strings"
	"time"
)

// 断网时 mihomo 会把每个失败的拨号都打成日志，每秒成百上千条。这些行既没信息
// 量又全是重复，写盘只会磨损硬盘。机制上分两步：定时探测联网状态；确认离线
// 期间直接丢弃这类噪音，恢复后再正常记录。

// netProbeTargets 是国内/国外的公共 DNS，只做 TCP 握手，不发任何数据。
var netProbeTargets = []string{"223.5.5.5:53", "1.1.1.1:53"}

// probeOnline 用一次 TCP 连接判断是否有网络。2 秒超时，不依赖 DNS。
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

// startNetWatch 每 15 秒探测一次；状态变化时只记一条日志（不写重复噪音）。
func (a *App) startNetWatch() {
	go func() {
		// 5 秒一次：断网要尽快知道，否则那几秒里内核日志仍会涌进来。
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				online := probeOnline()
				if online {
					a.setOffline(false)
				}
				// 探针判定离线时才主动置位；判定在线不强行覆盖日志密度给出的判断
				// （TUN 下探针可能"假成功"）。
			}
		}
	}()
}

// setOffline 切换离线状态：进入离线时立刻取消日志流订阅——不订阅就没有解析、
// 没有分配、没有写盘，这比任何限流都彻底。恢复时主循环会重新订阅。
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
		a.writeLogFile(coreEntry("warning", "检测到断网：已暂停内核日志流，恢复后自动继续"))
	} else {
		a.writeLogFile(coreEntry("info", "网络已恢复，重新订阅内核日志"))
	}
	a.invalidate()
}

// isNetNoise 判断一条内核日志是不是"断网期间的拨号噪音"。
func isNetNoise(payload string) bool {
	if payload == "" {
		return false
	}
	switch {
	case strings.Contains(payload, "dial tcp"), strings.Contains(payload, "dial udp"),
		strings.Contains(payload, "connectex"), strings.Contains(payload, "no such host"),
		strings.Contains(payload, "i/o timeout"), strings.Contains(payload, "network is unreachable"),
		strings.Contains(payload, "unreachable network"), strings.Contains(payload, "connection refused"):
		return true
	}
	return false
}
