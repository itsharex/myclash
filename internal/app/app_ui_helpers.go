package app

import (
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"

	"myclash/internal/config"
	"myclash/internal/core"
	"myclash/internal/settings"
)

// setPage is called on the UI thread whenever the visible navigation target
// changes. Background pollers read activePage without racing the UI.
func (a *App) setPage(page string) {
	a.side = page
	a.activePage.Store(page)
	if a.us != nil && a.us.Page.Peek() != page {
		a.us.Page.Set(page)
	}
}

func (a *App) onPage(page string) bool {
	v, _ := a.activePage.Load().(string)
	return v == page
}

func modeLabel(mode string) string {
	switch mode {
	case "global":
		return "全局"
	case "direct":
		return "直连"
	default:
		return "规则"
	}
}

func (a *App) options() config.Options {
	s := a.settings.Get()
	return config.Options{
		MixedPort:      s.Core.MixedPort,
		ControllerPort: s.Core.ControllerPort,
		Mode:           s.Core.Mode,
		LogLevel:       s.Core.LogLevel,
		AllowLAN:       s.Core.AllowLAN,
		IPv6:           s.Core.IPv6,
		DNS: config.DNSOptions{
			Enable:       s.DNS.Enable,
			Listen:       s.DNS.Listen,
			EnhancedMode: s.DNS.EnhancedMode,
			IPv6:         s.DNS.IPv6,
			Nameserver:   s.DNS.Nameserver,
			Fallback:     s.DNS.Fallback,
			FakeIPRange:  s.DNS.FakeIPRange,
		},
		Advanced: config.AdvancedOptions{
			UnifiedDelay:    a.unifiedDelay,
			TCPConcurrent:   a.tcpConcurrent,
			FindProcessMode: []string{"off", "strict", "always"}[clampIdx(a.findProcessIdx, 3)],
			Fingerprint:     a.fingerprint,
			InterfaceName:   a.iface,
			RoutingMark:     atoiSafe(a.routingMark),
		},
		Sniffer: config.SnifferOptions{
			Enable:              a.sniffEnable,
			ForceDNSMapping:     a.sniffForceDNS,
			OverrideDestination: a.sniffOverride,
			ParsePureIP:         a.sniffPureIP,
			HTTPPorts:           splitList(a.sniffHTTP),
			TLSPorts:            splitList(a.sniffTLS),
			QUICPorts:           splitList(a.sniffQUIC),
			SkipDomain:          splitList(a.sniffSkip),
			ForceDomain:         splitList(a.sniffForce),
			SkipSrc:             splitList(a.sniffSkipSrc),
			SkipDst:             splitList(a.sniffSkipDst),
		},
		TUN: config.TUNOptions{
			Enable:      a.tunActive(),
			Stack:       tunStacks[clampIdx(a.tunStackIdx, len(tunStacks))],
			Device:      a.tunDevice,
			MTU:         a.tunMTU,
			AutoRoute:   a.tunAutoRoute,
			StrictRoute: a.tunStrictRoute,
			DNSHijack:   a.tunDNSHijack,
			AutoDetect:  a.tunAutoDetect,
		},
	}
}

func (a *App) setError(err error) {
	if err == nil {
		return
	}
	// The log keeps the raw error (and its URL); the UI gets a classified
	// message with a next step.
	a.mu.Lock()
	a.errMsg = errorText(err, a.settings.Get().Core.MixedPort)
	msg := a.errMsg
	a.busy = false
	a.mu.Unlock()
	a.writeLogFile(core.LogEntry{Type: "error", Payload: err.Error()})
	a.notify("myclash 需要处理", msg)
	a.invalidate()
}

func (a *App) setStatus(msg string) {
	a.mu.Lock()
	a.status = msg
	a.mu.Unlock()
	a.invalidate()
}

func (a *App) setBusyError(err error) {
	a.setError(err)
}

// publish 把应用状态写成界面信号。只在 UI 线程调用：窗口启动时一次，之后每次
// invalidate 一次。视图只读这些信号，不读互斥字段。
func (a *App) publish() {
	now := time.Now()
	// 分级发布：状态 200ms（人眼无感），设置/订阅/外壳 2s，连通性结果 250ms。
	// 每次发布都会复制快照切片，频繁重建这些低频数据只是在喂 GC；内核（mihomo）
	// 自己的分配才是大头，这里只能把应用侧的稳态分配压到最低。
	// 内核的流量/连接采样本身就是 1 秒一次；以前 200ms 发布一次，等于每秒
	// 把 Proxies/Groups/... 这些集合信号无条件唤醒 5 次（nil 相等 = 每次都通知），
	// 于是概览的卡片和按钮每秒被销毁重建 5 次——点击丢、GC 涨，都是它。
	if now.Sub(a.lastStatePublish) >= time.Second {
		a.lastStatePublish = now
		a.us.Publish(a.state.View())
		a.publishPageState()
	}
	if now.Sub(a.lastAuxPublish) >= 2*time.Second {
		a.lastAuxPublish = now
		a.us.PublishSettings(a.settings.Get())
		profiles := a.profiles.List()
		if m, ok := a.profiles.CurrentMeta(); ok {
			a.us.PublishProfiles(profiles, m.Name)
		} else {
			a.us.PublishProfiles(profiles, "")
		}
		a.us.PublishShell(a.dark, a.cardOpacity(), a.fontFactor())
	}
	results, testing := a.siteSnapshot()
	if testing || now.Sub(a.lastSitePublish) >= 250*time.Millisecond {
		a.lastSitePublish = now
		a.us.PublishSites(results, testing)
	}
}

// publishAll 忽略限流，立刻发布全部状态：首帧和测试需要一份完整的初始值。
func (a *App) publishAll() {
	a.lastAuxPublish = time.Time{}
	a.publish()
}

// invalidate 是状态变化的唯一出口：在 UI 线程发布一次，再让窗口重绘。一次
// 发布只唤醒读到变化字段的绑定，界面树不重建。
func (a *App) invalidate() {
	if a.win != nil {
		a.win.Update(a.publish)
		a.win.Invalidate()
	}
}

func (a *App) updateUI(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

func modeIndex(mode string) int {
	switch mode {
	case "global":
		return 1
	case "direct":
		return 2
	default:
		return 0
	}
}

func themeIndex(theme string) int {
	switch theme {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func presetIndex(v string) int {
	switch v {
	case "clear":
		return 1
	case "solid":
		return 2
	}
	return 0
}

func densityIndex(v string) int {
	if v == "compact" {
		return 1
	}
	return 0
}

var (
	presets   = []string{"glass", "clear", "solid"}
	densities = []string{"comfortable", "compact"}
	tunStacks = []string{"system", "gvisor", "mixed", "mips"}
)

func (a *App) applyAppearance() {
	preset := presets[clampIdx(a.presetIdx, len(presets))]
	density := densities[clampIdx(a.densityIdx, len(densities))]
	blur := effectiveBlur(preset)
	if err := a.settings.Update(func(s *settings.Settings) {
		s.UI.Preset = preset
		s.UI.Blur = blur
		s.UI.Density = density
		s.UI.CardOpacity = a.opacity
		s.UI.FontSize = a.bodySize
		s.UI.FontFamily = a.fontFamily
	}); err != nil {
		a.setError(err)
		return
	}
	if a.win != nil {
		if preset == "glass" {
			a.win.SetVibrancy(mygo.VibrancyGlass)
		} else {
			a.win.SetVibrancy(mygo.VibrancyNone)
		}
		if preset != "solid" {
			_ = a.win.SetBackgroundColor("#00000000")
		}
		a.invalidate()
	}
}

func effectiveBlur(preset string) string {
	if preset == "glass" || preset == "acrylic" {
		return "deep"
	}
	return "none"
}

// panel is the working card's inner surface: the theme's wash, the theme's
// radius, a hairline border, and the user's card opacity folded into the fill.

// card is the working card itself: the same surface, raised off the ground.

// publishPageState pushes the interface's own state (page, busy, status, error)
// into a.us. It runs on the UI thread inside invalidate, the only publish path.
func (a *App) publishPageState() {
	if a.us == nil {
		return
	}
	a.mu.Lock()
	busy, status, msg := a.busy, a.status, a.errMsg
	a.mu.Unlock()
	if a.us.Busy.Peek() != busy {
		a.us.Busy.Set(busy)
	}
	if a.us.Status.Peek() != status {
		a.us.Status.Set(status)
	}
	if a.us.ErrMsg.Peek() != msg {
		a.us.ErrMsg.Set(msg)
	}
	// 导航的唯一来源是 a.us.Page（侧栏写它、外壳跟着它）。a.side 只是给后台
	// goroutine 判断“当前在哪一页”的镜像，由 setPage 单向同步，绝不反向覆盖。
}

func mihomoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/metacubex/mihomo" {
			return strings.TrimPrefix(dep.Version, "v")
		}
	}
	return ""
}

func (a *App) cardOpacity() float64 {
	s := a.settings.Get()
	if s.UI.Preset == "solid" {
		return 1
	}
	return s.UI.CardOpacity
}

func clampIdx(i, n int) int {
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

func logRetentionIndex(v string) int {
	switch v {
	case "forever":
		return 0
	case "day":
		return 1
	case "month":
		return 3
	default:
		return 2
	}
}

func logRetentionValue(idx int) string {
	values := []string{"forever", "day", "week", "month"}
	if idx < 0 || idx >= len(values) {
		return "week"
	}
	return values[idx]
}

func logLevelIndex(v string) int {
	switch v {
	case "debug":
		return 1
	case "warning":
		return 2
	case "error":
		return 3
	default:
		return 0
	}
}

func findProcessIndex(v string) int {
	switch v {
	case "off":
		return 0
	case "always":
		return 2
	default:
		return 1
	}
}

func atoiSafe(v string) int {
	n, _ := strconv.Atoi(v)
	return n
}

// density reads the published settings: views and their helpers never touch the
// store or the mutex-guarded fields.
func (a *App) density() string {
	if a.us == nil {
		return ""
	}
	return a.us.Settings.Peek().UI.Density
}

func (a *App) pagePad() float32 {
	if a.density() == "compact" {
		return 18
	}
	return 28
}

func (a *App) gap() float32 {
	if a.density() == "compact" {
		return 10
	}
	return 16
}

// applyAppAppearance hands the appearance setting to the official theme module;
// the light/dark changes that follow are reported by mygo.Theme.OnUpdated,
// which republishes them into a.us.Dark.
func (a *App) applyAppAppearance(theme string) {
	switch theme {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// vibrancyFor maps a blur level to the window material MyGo offers.
func vibrancyFor(blur string) mygo.Vibrancy {
	switch blur {
	case "none":
		return mygo.VibrancyNone
	case "medium":
		return mygo.VibrancyPopover
	case "deep":
		return mygo.VibrancyAcrylic
	}
	return mygo.VibrancySidebar
}

// hexColor is the CSS colour mygo.WindowOptions takes: what the window shows
// until the first frame is painted.
func hexColor(c style.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func hasArg(want string) bool {
	for _, arg := range os.Args[1:] {
		if arg == want {
			return true
		}
	}
	return false
}
