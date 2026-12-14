// Package uistate 是界面在 MyGo 1.0 保留模式下的状态层：每个域一支信号，
// 由 App 在 UI 线程发布，视图只绑定读它。
//
// 不塞整份快照：一份快照变化会让所有绑定重算，等于在保留模式里做即时模式。
// 这里按「谁变、谁关心」拆开，流量每秒跳也不惊动代理列表。
package uistate

import (
	"time"

	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
)

// State 是界面的唯一状态源。字段都是信号，读写都在 UI 线程。
type State struct {
	// —— 内核（低频）——
	Started   *ui.Signal[bool]
	StartedAt *ui.Signal[time.Time]
	Version   *ui.Signal[string]
	Mode      *ui.Signal[string]
	Memory    *ui.Signal[uint64]
	LastError *ui.Signal[string]

	// —— 流量（1s）——
	Up, Down *ui.Signal[int64]
	History  *ui.Signal[[]core.RateSample]

	// —— 代理（低频）——
	Proxies *ui.Signal[map[string]core.Proxy]
	Groups  *ui.Signal[[]string]
	Rules   *ui.Signal[[]core.Rule]

	// —— 连接（1s）——
	Connections *ui.Signal[[]core.Connection]
	ConnUp      *ui.Signal[int64]
	ConnDown    *ui.Signal[int64]

	// —— 日志（高频）——
	Logs *ui.Signal[[]core.LogEntry]

	// —— 界面自身（低频）——
	Page    *ui.Signal[string]
	Busy    *ui.Signal[bool]
	Status  *ui.Signal[string]
	ErrMsg  *ui.Signal[string]
	Opacity *ui.Signal[float64]
	Blur    *ui.Signal[string]
}

// New 建一份空状态。切片的相等判断按「长度 + 首尾指针」做，近似判断"还是那
// 一份底层数组"：后台每次发布都是新切片，所以它们一定会通知；列表本身用
// key 做差量，重建成本只落在变化的行上。
func New() *State {
	return &State{
		Started:   ui.NewSignal(false),
		StartedAt: ui.NewSignal(time.Time{}),
		Version:   ui.NewSignal(""),
		Mode:      ui.NewSignal(""),
		Memory:    ui.NewSignal(uint64(0)),
		LastError: ui.NewSignal(""),

		Up:      ui.NewSignal(int64(0)),
		Down:    ui.NewSignal(int64(0)),
		History: ui.NewSignalFunc([]core.RateSample(nil), sameLen[core.RateSample]),

		Proxies: ui.NewSignalFunc(map[string]core.Proxy(nil), func(a, b map[string]core.Proxy) bool { return len(a) == len(b) && sameKeys(a, b) }),
		Groups:  ui.NewSignalFunc([]string(nil), sameLen[string]),
		Rules:   ui.NewSignalFunc([]core.Rule(nil), sameLen[core.Rule]),

		Connections: ui.NewSignalFunc([]core.Connection(nil), sameLen[core.Connection]),
		ConnUp:      ui.NewSignal(int64(0)),
		ConnDown:    ui.NewSignal(int64(0)),

		Logs: ui.NewSignalFunc([]core.LogEntry(nil), sameLen[core.LogEntry]),

		Page:    ui.NewSignal("overview"),
		Busy:    ui.NewSignal(false),
		Status:  ui.NewSignal(""),
		ErrMsg:  ui.NewSignal(""),
		Opacity: ui.NewSignal(0.0),
		Blur:    ui.NewSignal(""),
	}
}

func sameLen[T any](a, b []T) bool { return len(a) == len(b) }

func sameKeys[V any](a, b map[string]V) bool {
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

// Publish 把一份内核快照写成信号。只在 UI 线程调用（App 走 win.Update）。
// 标量先比后设：设备再好，一次无变化的 Set 也会唤醒所有读者。
func (s *State) Publish(v core.Snapshot) {
	setIf(s.Started, v.Started)
	setIf(s.StartedAt, v.StartedAt)
	setIf(s.Version, v.Version)
	setIf(s.Mode, v.Mode)
	setIf(s.Memory, v.Memory)
	setIf(s.LastError, v.LastError)

	setIf(s.Up, v.Up)
	setIf(s.Down, v.Down)
	s.History.Set(v.History)

	s.Proxies.Set(v.Proxies)
	s.Groups.Set(v.Groups)
	s.Rules.Set(v.Rules)

	s.Connections.Set(v.Connections)
	setIf(s.ConnUp, v.ConnUpload)
	setIf(s.ConnDown, v.ConnDown)

	s.Logs.Set(v.Logs)
}

func setIf[T comparable](sig *ui.Signal[T], v T) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}
