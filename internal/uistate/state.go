// Package uistate 是界面在 MyGo 1.0 保留模式下的状态层：每个域一支信号，
// 由 App 在 UI 线程发布，视图只绑定读它。
//
// 不塞整份快照：一份快照变化会让所有绑定重算，等于在保留模式里做即时模式。
// 这里按「谁变、谁关心」拆开，流量每秒跳也不惊动代理列表。
package uistate

import (
	"time"

	"github.com/egoist/mygo/ui"

	"myclash/internal/config"
	"myclash/internal/core"
	"myclash/internal/settings"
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

	// —— 连通性测试（手动触发，逐站点回填）——
	SiteResults *ui.Signal[[]SiteResult]
	SiteTesting *ui.Signal[bool]

	// —— 编辑与重命名：界面显隐由它们驱动 ——
	EditorUID    *ui.Signal[string]
	OverrideMode *ui.Signal[int]
	RenameOpen   *ui.Signal[bool]
	RenameUID    *ui.Signal[string]
	RenameText   *ui.Signal[string]

	// —— 内存账单（手动刷新）——
	MemReport *ui.Signal[string]

	// —— 订阅同步状态：uid → "syncing" / "ok" / "失败：…" ——
	SyncState *ui.Signal[map[string]string]

	// —— 设置与配置（低频）——
	Settings       *ui.Signal[settings.Settings]
	Profiles       *ui.Signal[[]config.Profile]
	CurrentProfile *ui.Signal[string]

	// —— 界面自身（低频）——
	Page    *ui.Signal[string]
	Busy    *ui.Signal[bool]
	Status  *ui.Signal[string]
	ErrMsg  *ui.Signal[string]
	Opacity *ui.Signal[float64]
	Blur    *ui.Signal[string]

	// 外壳：明暗、卡片不透明度、字号系数。
	Dark        *ui.Signal[bool]
	CardOpacity *ui.Signal[float64]
	FontFactor  *ui.Signal[float32]

	// 页内态。它们只在界面上存在，本来就属于 UI，不该留在 App 的互斥字段里。
	ProxySearch *ui.Signal[string]
	// ProxyHideFailed 隐藏测不出来的节点（默认开）：节点多时既省眼力也省渲染。
	ProxyHideFailed  *ui.Signal[bool]
	ProxyExpanded    *ui.Signal[map[string]bool]
	ScrollProxyGroup *ui.Signal[string]
	LogsPaused       *ui.Signal[bool]
	SettingsSection  *ui.Signal[int]
	ConnDetailOpen   *ui.Signal[bool]
	ConnDetailID     *ui.Signal[string]
	PaletteOpen      *ui.Signal[bool]
	PaletteQuery     *ui.Signal[string]
	PaletteIndex     *ui.Signal[int]
	BaseEdit         *ui.Signal[string]
	UWPBusy          *ui.Signal[bool]
	UWPItems         *ui.Signal[[]string]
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
		History: ui.NewSignalFunc([]core.RateSample(nil), sameSlice[core.RateSample]),

		Proxies: ui.NewSignalFunc(map[string]core.Proxy(nil), sameProxyMap),
		Groups:  ui.NewSignalFunc([]string(nil), sameSlice[string]),
		Rules:   ui.NewSignalFunc([]core.Rule(nil), sameSlice[core.Rule]),

		Connections: ui.NewSignalFunc([]core.Connection(nil), sameSlice[core.Connection]),
		ConnUp:      ui.NewSignal(int64(0)),
		ConnDown:    ui.NewSignal(int64(0)),

		Logs: ui.NewSignalFunc([]core.LogEntry(nil), sameSlice[core.LogEntry]),

		SiteResults: ui.NewSignalFunc([]SiteResult(nil), sameSliceFn[SiteResult]),
		SiteTesting: ui.NewSignal(false),

		EditorUID:      ui.NewSignal(""),
		OverrideMode:   ui.NewSignal(0),
		RenameOpen:     ui.NewSignal(false),
		RenameUID:      ui.NewSignal(""),
		RenameText:     ui.NewSignal(""),
		MemReport:      ui.NewSignal(""),
		SyncState:      ui.NewSignalFunc(map[string]string(nil), nil),
		Settings:       ui.NewSignalFunc(settings.Settings{}, nil),
		Profiles:       ui.NewSignalFunc([]config.Profile(nil), sameSlice[config.Profile]),
		CurrentProfile: ui.NewSignal(""),

		Page:    ui.NewSignal("overview"),
		Busy:    ui.NewSignal(false),
		Status:  ui.NewSignal(""),
		ErrMsg:  ui.NewSignal(""),
		Opacity: ui.NewSignal(0.0),
		Blur:    ui.NewSignal(""),

		Dark:        ui.NewSignal(false),
		CardOpacity: ui.NewSignal(0.0),
		FontFactor:  ui.NewSignal(float32(1)),

		ProxySearch:      ui.NewSignal(""),
		ProxyHideFailed:  ui.NewSignal(true),
		ProxyExpanded:    ui.NewSignalFunc(map[string]bool(nil), nil),
		ScrollProxyGroup: ui.NewSignal(""),
		LogsPaused:       ui.NewSignal(false),
		SettingsSection:  ui.NewSignal(0),
		ConnDetailOpen:   ui.NewSignal(false),
		ConnDetailID:     ui.NewSignal(""),
		PaletteOpen:      ui.NewSignal(false),
		PaletteQuery:     ui.NewSignal(""),
		PaletteIndex:     ui.NewSignal(0),
		BaseEdit:         ui.NewSignal(""),
		UWPBusy:          ui.NewSignal(false),
		UWPItems:         ui.NewSignalFunc([]string(nil), nil),
	}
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

// PublishSettings 发布用户设置的当前值。
func (s *State) PublishSettings(v settings.Settings) { s.Settings.Set(v) }

// PublishProfiles 发布配置列表与当前配置名（空 = 没有）。
func (s *State) PublishProfiles(list []config.Profile, current string) {
	s.Profiles.Set(list)
	setIf(s.CurrentProfile, current)
}

// PublishShell 发布外壳用到的少量运行时值：明暗、卡片不透明度、字号系数。
func (s *State) PublishShell(dark bool, opacity float64, font float32) {
	setIf(s.Dark, dark)
	setIf(s.CardOpacity, opacity)
	setIf(s.FontFactor, font)
}

// SiteResult 是一次连通性探测的结果。界面只读它，不关心探测怎么发起。
type SiteResult struct {
	Name string
	OK   bool
	MS   int64
	Err  string
}

// PublishSites 发布一轮连通性测试的进度：每回来一个站点就发布一次，卡片跟着
// 逐个亮起来，而不是等全部结束。
func (s *State) PublishSites(results []SiteResult, testing bool) {
	s.SiteResults.Set(results)
	setIf(s.SiteTesting, testing)
}

// SetSync 记录一份订阅的同步状态。空字符串表示清掉（恢复成没有状态）。
func (s *State) SetSync(uid, state string) {
	next := make(map[string]string, len(s.SyncState.Peek()))
	for k, v := range s.SyncState.Peek() {
		next[k] = v
	}
	if state == "" {
		delete(next, uid)
	} else {
		next[uid] = state
	}
	s.SyncState.Set(next)
}

// sameSlice 用底层数组指针判断"还是同一份数据"：state.View() 在数据没变时共享
// 同一份切片，所以这个比较既准确又 O(1)。之前用 nil（每次都通知）会让界面每秒
// 重建所有列表，样式表/节点数组因此持续增长——pprof 里 56% 的堆就是它。
func sameSlice[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return &a[0] == &b[0]
}

func sameSliceFn[T any](a, b []SiteResult) bool { return sameSlice(a, b) }

// sameProxyMap 逐项比较：代理数量不多（几十个），每秒一次的成本可以忽略。
func sameProxyMap(a, b map[string]core.Proxy) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		other, ok := b[k]
		// Proxy 含 []string，不可比较；用它对外可见的字段做指纹即可。
		if !ok || other.Name != v.Name || other.Now != v.Now || other.Type != v.Type ||
			len(other.All) != len(v.All) {
			return false
		}
	}
	return true
}
