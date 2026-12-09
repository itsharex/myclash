package app

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"

	"myclash/internal/core"
)

// releaseCoreCaches drops connection/proxy bookkeeping that only describes a
// running core. The historical traffic samples stay: they are user data and are
// capped separately.
func (a *App) releaseCoreCaches() {
	a.mu.Lock()
	a.delays = map[string]int{}
	a.delayErrs = map[string]string{}
	a.speeds = map[string]float64{}
	a.speedErrs = map[string]string{}
	a.proxyNameCache = map[string][]string{}
	a.proxyExpanded = map[string]bool{}
	a.lastProxyNow = map[string]string{}
	a.connRates = map[string]connRate{}
	a.connListView = connListView{}
	a.frozenConns = nil
	a.frozenLogs = nil
	a.proxyProviders = nil
	a.ruleProviders = nil
	a.trafficView = nil
	a.mu.Unlock()
}

// trimIdleMemory returns empty Go heap pages to the OS after the core stops or
// the window leaves the screen. The runtime otherwise keeps a large GC reserve
// mapped, which is why "停止内核" alone did not lower Task Manager's number.
//
// It is deliberately opportunistic and one-shot at a time: a forced collection
// pauses the proxy briefly, so it waits until the UI is hidden or stopped and
// never runs on a timer while the user is actively using the window.
func (a *App) trimIdleMemory(reason string) {
	a.trimMemory(reason, false)
}

// trimMemory is trimIdleMemory with an option for a window that is visible but
// has not been touched for a while. Strictly idle time is safe to collect even
// while the core is running: no frame or input is waiting on the result.
func (a *App) trimMemory(reason string, allowActive bool) {
	if !a.trimPending.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer a.trimPending.Store(false)
		time.Sleep(2 * time.Second)
		if a.forceQuit.Load() {
			return
		}
		a.mu.Lock()
		stopped := a.phase != coreRunning
		hidden := a.uiHidden.Load() || a.uiMinimized.Load()
		busy := a.phase == coreStarting || a.phase == coreStopping
		a.mu.Unlock()
		if busy {
			return
		}
		if !allowActive && !stopped && !hidden {
			return
		}
		before, _, _ := processMemory()
		runtime.GC()
		debug.FreeOSMemory()
		after, _, _ := processMemory()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		a.writeLogFile(core.LogEntry{Type: "info", Payload: fmt.Sprintf(
			"已回收闲置内存（%s）：进程 %d MB → %d MB，Go 堆 %d MB，Sys %d MB",
			reason, before>>20, after>>20, m.HeapAlloc>>20, m.Sys>>20)})
	}()
}

// watchIdleMemory trims after five minutes without a view build. The view
// heartbeat only moves when the user interacts or a stream repaints, so this
// is idle time in the sense that matters to a person, not just an empty queue.
func (a *App) watchIdleMemory() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			beat := a.uiBeat.Load()
			if beat == 0 || time.Since(time.Unix(0, beat)) < 5*time.Minute {
				continue
			}
			a.trimMemory("窗口空闲", true)
		}
	}
}
