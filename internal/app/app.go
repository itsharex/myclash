package app

import (
	"context"
	"net/http"
	"os"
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
	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
)

type siteResult struct {
	Name string
	OK   bool
	MS   int64
	Err  string
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// App is the composition root: it owns the window, the core host, the profile
// store and every page's shared state. Pages are methods on *App, so they can
// read state without importing this package.
type App struct {
	dataDir string

	settings *settings.Store
	profiles *config.Store
	state    *core.State
	// store is the UI's single source of state in MyGo 1.0's retained mode:
	// invalidate publishes a snapshot here once per change, and every view
	// binding follows the fields it reads. Views never touch state directly.
	store *ui.Store[core.Snapshot]
	dark  bool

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
	brokenStreams int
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
	quitting  atomic.Bool
	logFile   *os.File
	logMu     sync.Mutex
	logWorkMu sync.Mutex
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

	connState         ui.ListState
	connDetailOpen    bool
	connDetail        core.Connection
	ruleState         ui.ListState
	logState          ui.ListState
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
	trafficState      ui.ListState
	uwpApps           []platform.UWPApp
	uwpSearch         string
	uwpLoaded         bool
	uwpBusy           bool
	uwpList           ui.ListState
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
	proxyProvState ui.ListState
	ruleProvState  ui.ListState
}

func (a *App) view() {
	// The hang watchdog only needs to know that the view is still being built.
	// It is a plain atomic store: nothing here may take a lock the watchdog
	// would then need after a deadlock.
	c := ui.Current()
	a.uiBeat.Store(time.Now().UnixNano())
	p := acrylic.For(a.dark)
	// Keep the component library's own text on the same scale as the pages,
	// otherwise buttons and chips stay 12.5px while paragraphs grow and the UI
	// looks like two different type sizes were pasted together.
	acrylic.SetTextScale(a.fontFactor())
	c.SetTheme(a.uiTheme(p))
	s := a.settings.Get()
	// TODO(mygo 1.0): c.Vibrancy() returns a ui.Reader[bool] in 1.0: read it with Get in a binding to follow it
	if s.UI.Preset == "solid" {
		acrylic.Ground(p)
	} else if s.UI.Preset == "glass" && !c.Vibrancy() {
		// Platform without a system material: use the in-app glass shader,
		// otherwise this preset would collapse to a flat transparent window.
		c.Root().Material(glass.Glass{Style: glass.Regular})
	} else {
		c.Root().Style(style.Background(style.Transparent))
	}
	// No window zoom. Zooming rebuilt the whole layout before each frame, made
	// the window appear to come apart while the slider moved, and crashed at
	// least once; it is also a control almost no desktop app offers. Text size
	// is handled per element instead (see fs()), which is what people actually
	// want when the UI "looks small".
	if c.Zoom() != 1 {
		c.SetZoom(1)
	}

	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	bar := c.TitleBar()
	topH := bar.Bottom
	if topH < 38 {
		topH = 38
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		// TODO(mygo 1.0): .Height(topH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(bar.Right + 12) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Height(topH), style.Gap(10), style.Align(style.Center), style.Padding(0, bar.Right+12, 0, bar.Left+14), style.BorderColor(p.Hairline), style.BorderWidth(0, 0, 1, 0)).DragWindow().
			Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("myclash").Style(style.FontSize(a.fs(14)), style.FontWeight(style.Bold))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("原生代理客户端").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
				ui.Spacer()
				s := a.state.View()
				if s.Started {
					acrylic.Chip(p, "运行中", p.Success)
				} else {
					acrylic.Chip(p, "已停止", p.InkSubtle)
				}
				if s.Mode != "" {
					acrylic.Chip(p, modeLabel(s.Mode), p.InkSubtle)
				}
				if a.tunEnable {
					acrylic.Chip(p, "TUN", p.Accent)
				}
				if platform.IsElevated() {
					acrylic.Chip(p, "管理员", p.Success)
				}
			})

		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
			a.sidebar(p)
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				// TODO(mygo 1.0): .Gap(a.gap()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(a.pagePad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Transparent), style.Overflow(style.Clip), style.Gap(a.gap()), style.Padding(a.pagePad())).Children(func() {
					a.router.View(func(r *ui.Route) {
						// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						switch {
						case r.Match("/overview"):
							r.Title("概览")
							a.pageOverview(p)
						case r.Match("/proxies"):
							r.Title("代理")
							a.pageProxies(p)
						case r.Match("/profiles"):
							r.Title("配置")
							a.pageProfiles(p)
						case r.Match("/connections"):
							r.Title("连接")
							a.pageConnections(p)
						case r.Match("/traffic"):
							r.Title("流量")
							a.pageTraffic(p)
						case r.Match("/rules"):
							r.Title("规则")
							a.pageRules(p)
						case r.Match("/logs"):
							r.Title("日志")
							a.pageLogs(p)
						case r.Match("/override"):
							r.Title("覆写")
							a.pageOverride(p)
						case r.Match("/resources"):
							r.Title("资源")
							a.pageResources(p)
						case r.Match("/tun"):
							r.Title("TUN")
							a.pageTUN(p)
						case r.Match("/dns"):
							r.Title("DNS")
							a.pageDNS(p)
						case r.Match("/sniffer"):
							r.Title("嗅探")
							a.pageSniffer(p)
						case r.Match("/uwp"):
							r.Title("UWP 回环")
							a.pageUWP(p)
						case r.Match("/sysproxy"):
							r.Title("系统代理")
							a.pageSysProxy(p)
						case r.Match("/settings"):
							r.Title("设置")
							a.pageSettings(p)
						default:
							ui.Text("页面不存在")
						}
					})
				})
				a.statusStrip(p)
			})
		})
	})
	a.commandPalette(p)
}

func (a *App) statusStrip(p acrylic.Palette) {
	s := a.state.View()
	// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Height(30), style.Background(style.Transparent), style.Padding(0, 24), style.Gap(14), style.Align(style.Center), style.BorderColor(p.Hairline), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("↓ %s", format.Rate(s.Down)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("↑ %s", format.Rate(s.Up)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("连接 %d", len(s.Connections)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// Show the process's real memory (what Task Manager reports), falling
		// back to the core's own counter where the OS figure is unavailable.
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if mem := formatMemory(s.Memory); mem != "" {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("内存 %s", mem).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		}
		ui.Spacer()
		a.mu.Lock()
		status := a.status
		a.mu.Unlock()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if status != "" {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(status).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		}
	})
}
