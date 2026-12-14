package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

// memoryReport 是"钱花在哪"的一张账单：Go 堆的分布，加上内核里各类数据的条数。
// 内存要靠这张表来砍，而不是猜。
func (a *App) memoryReport() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	snap := a.state.View()
	set := a.settings.Get()

	var b strings.Builder
	fmt.Fprintf(&b, "堆在用 %.1f MB · 堆系统 %.1f MB · 栈 %.1f MB · 进程系统 %.1f MB\n",
		mb(m.HeapInuse), mb(m.HeapSys), mb(m.StackInuse), mb(m.Sys))
	fmt.Fprintf(&b, "堆对象 %d · GC 次数 %d · goroutine %d\n", m.HeapObjects, m.NumGC, runtime.NumGoroutine())
	if priv, _, ok := processMemory(); ok {
		// 私有内存里除去 Go 自己的，就是 mmap 的 geo、Wintun/系统缓冲这类。
		extra := int64(priv) - int64(m.Sys)
		if extra < 0 {
			extra = 0
		}
		fmt.Fprintf(&b, "进程私有 %.1f MB · Go Sys %.1f MB · 非 Go 部分约 %.1f MB\n",
			mb(priv), mb(m.Sys), float64(extra)/(1<<20))
	}
	fmt.Fprintf(&b, "规则 %d · 代理 %d · 组 %d · 连接 %d · 日志 %d\n",
		len(snap.Rules), len(snap.Proxies), len(snap.Groups), len(snap.Connections), len(snap.Logs))
	fmt.Fprintf(&b, "延迟 %d · 测速 %d · 提供者 %d · 订阅 %d · TUN %v · 端口 %d\n",
		len(a.delays), len(a.speeds), len(a.proxyProviders)+len(a.ruleProviders),
		len(a.profiles.List()), set.TUN.Enable, set.Core.MixedPort)
	return b.String()
}

func mb(v uint64) float64 { return float64(v) / (1 << 20) }

// exportMemoryReport 把账单和一份 Go 堆快照写到数据目录：堆快照能用
// go tool pprof 打开，直接看是哪些类型在占内存。
func (a *App) exportMemoryReport() error {
	dir := filepath.Join(a.dataDir, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	stamp := time.Now().Format("20060102-150405")
	txt := filepath.Join(dir, "memory-"+stamp+".txt")
	if err := os.WriteFile(txt, []byte(a.memoryReport()), 0o644); err != nil {
		return err
	}
	prof := filepath.Join(dir, "heap-"+stamp+".pprof")
	f, err := os.Create(prof)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := pprof.WriteHeapProfile(f); err != nil {
		return err
	}
	a.setStatus("内存报告已导出到 " + dir)
	return nil
}
