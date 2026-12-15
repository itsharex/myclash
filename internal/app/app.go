package app

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"myclash/internal/config"
	"myclash/internal/core"
	"myclash/internal/platform"
	"myclash/internal/settings"
	"myclash/internal/ui/format"
	"myclash/internal/uistate"
)

// siteResult 是连通性测试的结果，类型定义在 uistate 里——界面只认那份。
type siteResult = uistate.SiteResult

// App is the composition root: it owns the window, the core host, the profile
// store and every page's shared state. Pages are methods on *App, so they can
// read state without importing this package.
type App struct {
	dataDir string

	settings *settings.Store
	profiles *config.Store
	state    *core.State
	// us is the UI's state in MyGo 1.0's retained mode: invalidate publishes
	// into it on the UI thread, and every view binding follows the fields it
	// reads. Views never touch state or settings directly.
	us   *uistate.State
	dark bool

	host   core.Host
	client *core.Client

	sysproxy      platform.SysProxy
	systemProxy   bool
	proxySnapshot platform.ProxySnapshot
	proxyOwned    bool
	proxyModeIdx  int
	pacServer     *http.Server
	pacURL        string

	win    *mygo.Window
	tray   *mygo.Tray
	router *ui.Router
	side   string
	// activePage mirrors side for background goroutines; side itself is only
	// touched on the UI thread.
	activePage atomic.Value // string

	ctx              context.Context
	cancel           context.CancelFunc
	rootCancel       context.CancelFunc
	streamCancel     context.CancelFunc
	autoUpdateCancel context.CancelFunc

	mu      sync.Mutex
	busy    bool
	phase   corePhase
	coreGen int
	// brokenStreams counts the REST streams that have disconnected for the
	// current core; three means the core is not serving anything any more.
	// streamsDown 记录当前哪些流断了：按名字跟踪，恢复一个就少一个，
	// 不会像计数器那样把历史失败累计成永久降级。
	streamsDown map[string]bool
	// tunGuardRestarts counts automatic TUN rebuilds for the current session.
	// It lives on the App because restartCore changes coreGen, and a
	// guard-local counter reset with every restart, defeating the cap.
	tunGuardRestarts int
	// hotkeyFailures lists shortcuts another program already owns, so the
	// settings page can say which ones are not in effect.
	hotkeyFailures []string
	// tunFailure / tunFailureKind hold the classified reason the last TUN
	// creation failed, so the UI can show an actionable sentence instead of
	// "内核在运行，但没有找到 TUN 网卡".
	tunFailure     string
	tunFailureKind tunFailureKind
	restartPending bool
	elevating      bool
	instance       *instanceServer
	// pendingRestore is set when the app should re-apply the system proxy
	// after the core becomes ready. Using a flag instead of guessing from
	// timers removes the "请先启动内核" race on launch.
	restoreSystemProxyOnStart bool
	// crashedProxy records that proxy-snapshot.json was found at startup: the
	// previous run ended abnormally and the machine may still point at a dead
	// port. The proxy is restored and the user is told; it is not re-enabled.
	crashedProxy bool
	errMsg       string
	status       string

	subURL           string
	renameUID        string
	renameText       string
	mixed            string
	controller       string
	modeIdx          int
	logLevelIdx      int
	themeIdx         int
	presetIdx        int
	densityIdx       int
	opacity          float64
	bodySize         float64
	fontFamily       string
	fontChoices      []string
	settingsReloaded error
	zoomApplied      float32
	monochromeIcons  bool
	languageIdx      int
	hotkeyShow       string
	hotkeyProxy      string
	hotkeyTUN        string
	hotkeyMode       string
	hotkeyQuit       string
	settingsSection  string
	bypass           string
	updateBusy       bool
	updateStatus     string
	updateVersion    string
	updateNotes      string
	updateProgress   float64
	autoStart        bool
	notifications    bool
	openAtLogin      bool
	closeTray        bool
	askOnClose       bool
	forceQuit        atomic.Bool
	uiBeat           atomic.Int64
	uiHidden         atomic.Bool
	uiMinimized      atomic.Bool
	// trimPending keeps repeated hide/stop events from queueing several
	// FreeOSMemory passes at once.
	trimPending atomic.Bool
	// quitting is set once the quit sequence has started, so finishShutdown can
	// tell a real quit (supervised cleanup) from a restart preparation.
	quitting atomic.Bool
	logFile  *os.File
	logBuf   *bufio.Writer
	logMu    sync.Mutex
	// offline 由 startNetWatch 与拨号失败密度共同维护：断网期间暂停日志流。
	offline atomic.Bool
	// logStreamStop 取消当前的日志流订阅（断网时用）。
	logStreamMu   sync.Mutex
	logStreamStop context.CancelFunc
	// 拨号失败密度：一秒内超过阈值就判定离线，不依赖探针。
	noiseWinStart time.Time
	noiseWinCount int
	// 去重：上一次写入的 payload 与时间。
	lastLogPayload string
	lastLogAt      time.Time
	// 落盘限速：每秒的窗口起点/计数/被折叠的条数。
	logRateStart time.Time
	logRateCount int
	logDropped   int
	logWorkMu    sync.Mutex
	// logBytes tracks how much this process has written since the file was
	// opened or last cleared, so the size cap can be enforced without an
	// os.Stat syscall on every single log line.
	logBytes         int64
	logPath          string
	logPending       []core.LogEntry
	logCapBytes      int64
	logWriteErr      error
	paintMu          sync.Mutex
	lastTrafficPaint time.Time
	lastConnPaint    time.Time

	connDetailOpen    bool
	connDetail        core.Connection
	connSearch        string
	ruleSearch        string
	logSearch         string
	logLevelFilter    int
	logRetentionIdx   int
	logMaxMB          int
	logMaxText        string
	webdavURL         string
	webdavUser        string
	webdavPass        string
	testDelayURL      string
	testSpeedURL      string
	siteResults       []siteResult
	siteTesting       bool
	paletteOpen       bool
	paletteQuery      string
	paletteIndex      int
	floating          *mygo.Window
	trafficPath       string
	trafficHistory    []trafficPoint
	trafficView       []trafficPoint // reused read-only snapshot for the traffic page
	lastTrafficSave   time.Time
	lastTrafficFlush  time.Time
	trafficPending    []trafficPoint
	uwpApps           []platform.UWPApp
	uwpSearch         string
	uwpLoaded         bool
	uwpBusy           bool
	proxySearch       string
	proxySortIdx      int
	proxyExpanded     map[string]bool
	proxyNameCache    map[string][]string
	proxyCacheGen     int
	proxyColsIdx      int
	proxyLastSearch   string
	proxyGroup        string
	proxyNode         string
	lastProxyNow      map[string]string
	connRates         map[string]connRate
	connSortIdx       int
	scrollProxyGroup  string
	logsPaused        bool
	connPaused        bool
	frozenConns       []core.Connection
	connFrozenVersion int
	connListView      connListView
	frozenLogs        []core.LogEntry
	override          *editor.State
	overrideUID       string
	overrideMode      int
	overrideScript    *editor.State
	overrideScriptUID string
	baseEdit          *editor.State
	baseUID           string
	dnsName           string
	dnsEnable         bool
	dnsListen         string
	dnsNameservers    string
	dnsFallback       string
	dnsFakeIPRange    string
	dnsModeIdx        int
	unifiedDelay      bool
	tcpConcurrent     bool
	findProcessIdx    int
	fingerprint       string
	iface             string
	routingMark       string
	sniffEnable       bool
	sniffForceDNS     bool
	sniffOverride     bool
	sniffPureIP       bool
	sniffHTTP         string
	sniffTLS          string
	sniffQUIC         string
	sniffSkip         string
	sniffForce        string
	sniffSkipSrc      string
	sniffSkipDst      string
	tunEnable         bool
	tunStackIdx       int
	tunDevice         string
	tunMTU            int
	tunAutoRoute      bool
	tunStrictRoute    bool
	tunDNSHijack      bool
	tunAutoDetect     bool
	tunProxyWasOn     bool
	tunAdapter        tunAdapterInfo
	tunAdapterPresent bool
	// tunAdapterCreated is set when a core start requested TUN, and cleared when
	// the device has been removed. Cleanup keys off this rather than the setting,
	// because the setting is flipped off before cleanup runs.
	tunAdapterCreated bool
	// lastTUNError keeps the newest TUN failure the core logged. Scanning the live
	// log window lost it under heavy traffic, and then the UI degraded to "no
	// adapter" even though the reason was known.
	lastTUNError    string
	tunAdapterGen   int
	tunDevicesCache *tunDeviceList
	// 分级发布的时间戳：状态 / 低频数据 / 连通性结果。
	lastStatePublish time.Time
	lastAuxPublish   time.Time
	lastSitePublish  time.Time
	// tunLiveDevice is the adapter name this run actually created, which can
	// differ from tunDevice when an override script replaces the tun block.
	// Cleanup must target this name, or the real adapter is left behind and the
	// next start fails on the leftover device.
	tunLiveDevice string
	lastFailover  time.Time
	// failoverMisses counts consecutive health sweeps that found no
	// reachable node. A single failed probe during a brief network blip
	// must not turn into a permanent red banner; the warning is only
	// published after the second miss and is cleared by the next success.
	failoverMisses int
	delays         map[string]int
	delayErrs      map[string]string
	speeds         map[string]float64
	speedErrs      map[string]string
	proxyProviders []core.Provider
	ruleProviders  []core.Provider
}

func (a *App) view() {
	// The hang watchdog only needs to know that the view is still being built.
	// It is a plain atomic store: nothing here may take a lock the watchdog
	// would then need after a deadlock.
	c := ui.Current()
	a.uiBeat.Store(time.Now().UnixNano())
	// Tests build an App by hand; a real one always has this (app_lifecycle).
	if a.us == nil {
		a.us = uistate.New()
	}
	// No window zoom. Zooming rebuilt the whole layout before each frame, made
	// the window appear to come apart while the slider moved, and crashed at
	// least once; it is also a control almost no desktop app offers. Text size
	// is handled per element instead (see fs()), which is what people actually
	// want when the UI "looks small".
	// 缩放是窗口能力，只在建视图时读一次：用 Untrack 明说这是有意的。
	if ui.Untrack(func() float32 { return c.Zoom() }) != 1 {
		c.SetZoom(1)
	}
	// a.theme(), fs() and the root material are build-time values, so the shell
	// is rebuilt when the look changes instead of keeping half-old colours and
	// half-old type sizes.
	ui.DynamicOn(a.shellKey, func(string) { a.shell(c) })
}

// shellKey is what the shell is rebuilt on: only the dimensions that decide
// how it is built. Traffic and core state change every second and are bound,
// not rebuilt.
func (a *App) shellKey() string {
	set := a.us.Settings.Get()
	return strconv.FormatBool(a.us.Dark.Get()) + "|" +
		set.UI.Preset + "|" + set.UI.Density + "|" +
		strconv.FormatFloat(float64(a.us.FontFactor.Get()), 'f', 3, 32)
}

// shell builds the window frame once: top bar, sidebar, page area, status bar.
func (a *App) shell(c *ui.Context) {
	t := a.theme()
	c.SetTheme(t)
	// shell 由 shellKey 重建，所以这里读一次就够，不需要跟随。
	set := a.us.Settings.Peek()
	// The ground: a solid preset paints the theme's background, a glass preset
	// leaves it transparent over the system material, or over the in-app glass
	// shader on platforms without one. Vibrancy is a platform capability that
	// does not change while the window is open, so it is read here.
	switch {
	case set.UI.Preset == "solid":
		c.Root().Style(style.Background(t.Background))
	case set.UI.Preset == "glass" && !c.Vibrancy().Peek():
		c.Root().Material(glass.Glass{Style: glass.Regular})
	default:
		// 系统材质之上盖一层很薄的纱：既能留住玻璃的模糊，又让文字有对比度。
		// 纱太厚会把材质糊成一片死色（浅色尤其明显）。
		// 浅色要更实的底：0.34 会让深色壁纸透成脏灰，整窗看着像没上色。
		veil := float32(0.68)
		if t.Dark {
			veil = 0.55
		}
		c.Root().Style(style.Background(t.Background.Alpha(veil)))
	}

	bar := c.TitleBar()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		a.topBar(t, bar)
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
			a.sidebar()
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
				// 页面自己决定要不要滚动：带列表/表格的页面要一个"有界"的父
				// 容器，塞进 ScrollView 里它们会被撑到全部行高（最多 4096 行），
				// 于是既滚不动、又留一大片空白。
				ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(func() {
					ui.DynamicOn(func() string { return a.us.Page.Get() }, a.page)
				})
				a.statusBar(t)
			})
		})
	})
	a.commandPalette()
}

// topBar is the window's top: title, subtitle and status chips. The room the
// window controls take is a Reader, so the height and the insets follow it.
func (a *App) topBar(t *ui.Theme, bar ui.Reader[ui.TitleBar]) {
	ui.Row().DragWindow().Style(
		style.Width(style.Fill), style.Align(style.Center),
		style.BorderWidth(0, 0, 1, 0), style.BorderColor(t.Border),
		style.Dynamic(func() style.Attr {
			b := bar.Get()
			h := b.Bottom
			if h < 38 {
				h = 38
			}
			return style.Of(style.Height(h), style.Padding(0, b.Right+12, 0, b.Left+14))
		}),
	).Children(func() {
		ui.Toolbar(func() {
			ui.Text("myclash").Style(style.FontSize(a.fs(14)), style.FontWeight(style.Bold))
			ui.Text("原生代理客户端").Style(style.FontSize(a.fs(11)), style.TextColor(t.TextMuted))
			ui.Spacer()
			ui.Badge(func() string {
				switch {
				case a.us.Busy.Get():
					return "处理中"
				case a.us.Started.Get():
					return "运行中"
				}
				return "已停止"
			})
			ui.Show(func() bool { return a.us.Mode.Get() != "" }, func() {
				ui.Badge(func() string { return modeLabel(a.us.Mode.Get()) })
			})
			// 管理员和"运行中/规则"是同一类身份标识，放在一起；常驻指标靠右。
			if platform.IsElevated() {
				// 和"运行中/规则"同一层级的信息，用同样的灰，不用绿色抢戏。
				ui.Text("管理员").Style(style.FontSize(a.fs(11)), style.TextColor(t.TextMuted))
			}
			ui.Spacer()
			meta := func(fn func() string) ui.Element {
				return ui.Text(fn).Style(style.FontSize(a.fs(11)), style.TextColor(t.TextMuted), style.NoShrink(true))
			}
			// 窗口变窄时从尾巴开始裁：先保速度，再保连接数，内存最后。
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Padding(0, 10),
				style.MinWidth(0), style.Overflow(style.Clip)).Children(func() {
				meta(func() string { return "↓ " + format.Rate(a.us.Down.Get()) })
				meta(func() string { return "↑ " + format.Rate(a.us.Up.Get()) })
				meta(func() string { return "连接 " + strconv.Itoa(len(a.us.Connections.Get())) })
				ui.Show(func() bool { return formatMemory(a.us.Memory.Get()) != "" }, func() {
					meta(func() string { return "内存 " + formatMemory(a.us.Memory.Get()) })
				})
			})
		})
	})
}

// page wraps the chosen page in the container it needs: pages with a List or
// Table get a bounded box they can fill and scroll themselves; the rest get a
// scrolling page. Putting a List inside a ScrollView would expand it to every
// row and leave the window half empty.
func (a *App) page(page string) {
	pad, gap := a.pagePad(), a.gap()
	if pageOwnsScroll(page) {
		ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Height(style.Fill),
			style.MinHeight(0), style.Gap(gap), style.Padding(pad)).Children(func() {
			a.pageContent(page)
		})
		return
	}
	// 注意：ScrollView 的基样式就是 Overflow(Scroll)，这里再写 Overflow(Clip)
	// 会把它自己的滚动能力覆盖掉——那就是之前"怎么都滚不动"的原因。
	ui.ScrollView().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0),
		style.Background(style.Transparent),
		style.Gap(gap), style.Padding(pad)).Children(func() {
		a.pageContent(page)
	})
}

func pageOwnsScroll(page string) bool {
	switch page {
	case "proxies", "connections", "rules", "logs", "resources", "uwp", "override", "profiles":
		return true
	}
	return false
}

// pageContent dispatches the page the sidebar chose. Each page builds once and
// binds what changes inside it.
func (a *App) pageContent(page string) {
	switch page {
	case "overview":
		a.pageOverview()
	case "proxies":
		a.pageProxies()
	case "profiles":
		a.pageProfiles()
	case "connections":
		a.pageConnections()
	case "traffic":
		a.pageTraffic()
	case "rules":
		a.pageRules()
	case "logs":
		a.pageLogs()
	case "override":
		a.pageOverride()
	case "resources":
		a.pageResources()
	case "tun":
		a.pageTUN()
	case "dns":
		a.pageDNS()
	case "sniffer":
		a.pageSniffer()
	case "uwp":
		a.pageUWP()
	case "sysproxy":
		a.pageSysProxy()
	case "settings":
		a.pageSettings()
	default:
		ui.Text("页面不存在")
	}
}

// statusBar is the window's bottom line: rates, connections, memory, mode and
// the core version, each bound to a.us so a per-second change repaints a few
// texts instead of the tree.
// statusBar 是底部的消息条：只报"刚发生了什么"（错误优先，其次状态）。
// 网速、连接数、内存这些常驻数字搬到了顶栏，不重复占地方。
func (a *App) statusBar(t *ui.Theme) {
	ui.Show(func() bool { return a.us.ErrMsg.Get() != "" || a.us.Status.Get() != "" }, func() {
		ui.Row().Style(
			style.Height(26), style.Background(style.Transparent), style.Padding(0, 24),
			style.Gap(8), style.Align(style.Center),
			style.BorderColor(t.Border), style.BorderWidth(1, 0, 0, 0),
		).Children(func() {
			ui.Text(func() string {
				if msg := a.us.ErrMsg.Get(); msg != "" {
					return msg
				}
				return a.us.Status.Get()
			}).Style(style.FontSize(a.fs(11)), style.TextColor(func() style.Color {
				if a.us.ErrMsg.Get() != "" {
					return t.Danger
				}
				return t.TextMuted
			}), style.SingleLine(true))
		})
	})
}
