package app

import (
	"errors"
	"fmt"
	"net"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
	"myclash/internal/settings"
)

// TUN 表单的编辑缓冲。它们是界面自己的状态：值来自已保存的设置，改动在按下
// 「保存并重启内核」时才写回设置。开关是例外，它一按就生效——用户按的就是
// 「现在打开」。
var (
	tunEnableSig = ui.NewSignal(false)
	tunStackSig  = ui.NewSignal(0)
	tunDeviceSig = ui.NewSignal("")
	tunMTUSig    = ui.NewSignal("")
	tunRouteSig  = ui.NewSignal(false)
	tunStrictSig = ui.NewSignal(false)
	tunHijackSig = ui.NewSignal(false)
	tunDetectSig = ui.NewSignal(false)
)

// pageTUN 是 TUN 页：一个开关，一张表单，一张诊断表。视图只跑一次，成败都
// 是绑定。
func (a *App) pageTUN() {
	t := a.theme()
	a.startLivePulse()
	a.seedTunForm()
	a.watchTunForm()

	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text("TUN").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Text("虚拟网卡接管全局流量；开启需要管理员权限").
				Style(s.FontSize(a.fs(12)), s.TextColor(t.TextMuted))
		})

		ui.Show(func() bool { return a.us.ErrMsg.Get() != "" }, func() {
			ui.Text(func() string { return a.us.ErrMsg.Get() }).
				Style(s.FontSize(a.fs(12)), s.TextColor(t.Danger))
		})

		ui.Column().Style(s.Gap(12), s.Padding(14), s.Radius(t.Radius),
			s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
			a.tunEnableRow(t)

			ui.Form(func() {
				ui.Field("协议栈", func() {
					ui.Segmented(tunStackSig, "System", "GVisor", "Mixed", "Mips")
				})
				ui.Field("网卡名", func() {
					ui.TextInput(tunDeviceSig).Placeholder("myclash")
				})
				ui.Field("MTU", func() {
					ui.TextInput(tunMTUSig).Placeholder("9000")
				})
				ui.Field("路由", func() {
					ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
						ui.Checkbox(tunRouteSig, "自动路由")
						ui.Checkbox(tunStrictSig, "严格路由")
						ui.Checkbox(tunHijackSig, "DNS 劫持")
						ui.Checkbox(tunDetectSig, "自动探测接口")
					})
				})
			})

			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Button("保存并重启内核").OnClick(func() { a.applyTunForm() })
				ui.Button("只重载当前设置").OnClick(func() { a.restartCore() })
			})
		})

		a.tunDiagnostics(t)
		a.tunDeviceSection()
	})
}

// tunEnableRow 是卡片顶上那一行：解释 + 开关。
//
// 开关反映实际生效的状态，不是存储的偏好：没有提权时偏好可以是 true 而没有
// 虚拟网卡，勾上就等于谎报一条不存在的隧道。在这种状态下去动它，走的是提权
// 那条路。
func (a *App) tunEnableRow(t *ui.Theme) {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text("启用虚拟网卡").Style(s.FontSize(a.fs(14)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Text(func() string {
				set := a.us.Settings.Get()
				if !set.TUN.Enable {
					return "关闭时完全走系统代理与规则分流"
				}
				if a.tunStateText() == "已生效（虚拟网卡在运行）" {
					return "已生效：虚拟网卡在运行"
				}
				return "已写入配置，等内核启动虚拟网卡"
			}).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
		})
		ui.Switch(tunEnableSig, "")
	})
}

// tunDiagnostics 是诊断表：每行一个绑定值，原因直接说在界面上，而不是让用户
// 去猜「内核在运行，但没有找到 TUN 网卡」。
func (a *App) tunDiagnostics(t *ui.Theme) {
	ui.Column().Style(s.Gap(6), s.Padding(14), s.Radius(t.Radius),
		s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
		ui.Text("诊断").Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.TextColor(t.Text))
		a.tunDiag(t, "内核", func() string { return startedText(a.us.Started.Get()) })
		a.tunDiag(t, "权限", elevationText)
		a.tunDiag(t, "协议栈", func() string {
			return tunStacks[clampIdx(tunStackSig.Get(), len(tunStacks))]
		})
		a.tunDiag(t, "TUN", func() string {
			livePulse.Get()
			return a.tunStateText()
		})
		a.tunDiag(t, "网卡", func() string {
			livePulse.Get()
			return a.tunDeviceText()
		})
		a.tunDiag(t, "系统代理", func() string {
			return proxyText(a.us.Settings.Get().Proxy.SystemEnabled)
		})
		ui.Show(func() bool { return tunEnableSig.Get() && !platform.IsElevated() }, func() {
			ui.Text(elevationShort()).
				Style(s.FontSize(a.fs(11)), s.TextColor(t.Warning))
		})
	})
}

// tunDiag 是一行「标签 + 绑定值」。
func (a *App) tunDiag(t *ui.Theme, label string, value func() string) {
	ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Text(label).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.Width(90))
		ui.Text(value).Style(s.FontSize(a.fs(11)), s.TextColor(t.Text))
	})
}

// tunStateText 是 TUN 的一句话状态。调用者读一次心跳，让探测结果能落到界面上。
func (a *App) tunStateText() string {
	if !tunEnableSig.Peek() {
		return "未开启"
	}
	if !platform.IsElevated() {
		return "未生效（" + elevationShort() + "）"
	}
	started := a.us.Started.Peek()
	kind, _ := a.tunFailureSnapshot()
	switch {
	case started && a.tunAdapterSnapshot().Found:
		return "已生效（虚拟网卡在运行）"
	case started && kind != tunFailureNone:
		return "创建失败（" + tunFailureShort(kind) + "）"
	case started:
		// 内核起来了，既没有网卡也没有报出的原因：仍然不能说 TUN 能用。
		return "未生效（没有虚拟网卡）"
	}
	return "已开启，等内核启动"
}

// tunDeviceText 是诊断表里「网卡」一行。
func (a *App) tunDeviceText() string {
	probe := a.tunAdapterSnapshot()
	switch {
	case probe.Found:
		return probe.summary(tunDeviceSig.Peek())
	case tunEnableSig.Peek() && !platform.IsElevated():
		return "尚未创建（提权后才会有）"
	case !tunEnableSig.Peek():
		return "已关闭，不占用系统网卡"
	}
	return probe.summary(tunDeviceSig.Peek())
}

// tunFormSnapshot 是表单对上的一份设置，只比它自己关心的字段：设置每秒都会
// 被重新发布一次，只有真的变了才该覆盖用户正在写的表单。
type tunFormSnapshot struct {
	enable                            bool
	stack                             int
	device, mtu                       string
	autoRoute, strict, hijack, detect bool
}

func tunSnapshotOf(set settings.Settings) tunFormSnapshot {
	return tunFormSnapshot{
		enable:    set.TUN.Enable,
		stack:     tunStackIndex(set.TUN.Stack),
		device:    set.TUN.Device,
		mtu:       fmt.Sprint(set.TUN.MTU),
		autoRoute: set.TUN.AutoRoute,
		strict:    set.TUN.StrictRoute,
		hijack:    set.TUN.DNSHijack,
		detect:    set.TUN.AutoDetect,
	}
}

// seedTunForm 把设置接进编辑缓冲：进页先种一次，之后设置真变了才同步（切配
// 置、托盘改了设置）。
func (a *App) seedTunForm() {
	ui.Watch(func() tunFormSnapshot { return tunSnapshotOf(a.us.Settings.Get()) }, func(v, prev tunFormSnapshot) {
		if v == prev {
			return
		}
		tunEnableSig.Set(v.enable)
		tunStackSig.Set(v.stack)
		tunDeviceSig.Set(v.device)
		tunMTUSig.Set(v.mtu)
		tunRouteSig.Set(v.autoRoute)
		tunStrictSig.Set(v.strict)
		tunHijackSig.Set(v.hijack)
		tunDetectSig.Set(v.detect)
	})
}

// watchTunForm 把开关接到动作上：它一动就生效，不等保存。
func (a *App) watchTunForm() {
	ui.Watch(func() bool { return tunEnableSig.Get() }, func(v, _ bool) {
		a.applyTunEnable(v)
	})
}

// applyTunEnable 立即打开或关闭 TUN：打开走提权那条路，关闭顺手清掉网卡。
func (a *App) applyTunEnable(on bool) {
	if on == a.us.Settings.Peek().TUN.Enable {
		return
	}
	a.tunEnable = on
	if on {
		a.toggleTUN()
		return
	}
	a.saveTUN()
	a.cleanupTunAdapterAsync("关闭 TUN")
}

// applyTunForm 把表单写回设置，需要时重启内核。
func (a *App) applyTunForm() {
	a.tunEnable = tunEnableSig.Peek()
	a.tunStackIdx = clampIdx(tunStackSig.Peek(), len(tunStacks))
	a.tunDevice = strings.TrimSpace(tunDeviceSig.Peek())
	a.tunMTU = atoiSafe(strings.TrimSpace(tunMTUSig.Peek()))
	a.tunAutoRoute = tunRouteSig.Peek()
	a.tunStrictRoute = tunStrictSig.Peek()
	a.tunDNSHijack = tunHijackSig.Peek()
	a.tunAutoDetect = tunDetectSig.Peek()
	a.saveTUN()
	if a.tunEnable {
		a.restartCore()
	}
	a.invalidate()
}

// tunStackIndex 把设置里的协议栈名换成下拉的序号。
func tunStackIndex(name string) int {
	for i, stack := range tunStacks {
		if strings.EqualFold(stack, name) {
			return i
		}
	}
	return clampIdx(0, len(tunStacks))
}

func (a *App) saveTUN() {
	if a.tunEnable && a.systemProxy {
		a.toggleSystemProxy(false)
		a.tunProxyWasOn = true
	}
	if !a.tunEnable && a.tunProxyWasOn {
		a.toggleSystemProxy(true)
		a.tunProxyWasOn = false
	}
	stack := tunStacks[clampIdx(a.tunStackIdx, len(tunStacks))]
	if a.tunMTU <= 0 || a.tunMTU > 65535 {
		a.tunMTU = 9000
	}
	if a.tunDevice == "" {
		a.tunDevice = "myclash"
	}
	// Wintun takes the name straight to WintunCreateAdapter, and the adapter's
	// GUID is derived from it, so it must be a sane adapter name. Reject what
	// Windows would reject, with a message the user can act on instead of a
	// silent failure later.
	if msg := validateTunDevice(a.tunDevice); msg != "" {
		a.setError(errors.New(msg))
		a.invalidate()
		return
	}
	if err := a.settings.Update(func(s *settings.Settings) {
		s.TUN.Enable = a.tunEnable
		s.TUN.Stack = stack
		s.TUN.Device = a.tunDevice
		s.TUN.MTU = a.tunMTU
		s.TUN.AutoRoute = a.tunAutoRoute
		s.TUN.StrictRoute = a.tunStrictRoute
		s.TUN.DNSHijack = a.tunDNSHijack
		s.TUN.AutoDetect = a.tunAutoDetect
	}); err != nil {
		a.setError(err)
		return
	}
	a.invalidate()
}

// elevationText must be precise. "已授权" is only true when the token is really
// elevated; an administrator who launched without UAC consent is a third state,
// and calling them "普通用户" hides the one action that fixes TUN.
// elevationShort is the compact form for the diagnostics table.
func elevationShort() string {
	switch platform.CurrentElevation() {
	case platform.ElevationAdminNotElevated:
		return "管理员账户未提权，需右键以管理员身份运行"
	case platform.ElevationStandard:
		return "当前用户不是管理员"
	}
	return ""
}

func elevationText() string {
	switch platform.CurrentElevation() {
	case platform.ElevationElevated:
		return "已提权（管理员令牌）"
	case platform.ElevationAdminNotElevated:
		return "管理员账户，但未提权（需右键以管理员身份运行）"
	}
	return "普通用户（无管理员权限）"
}

func startedText(started bool) string {
	if started {
		return "运行中"
	}
	return "已停止"
}

func interfaceText(name string) string {
	if name == "" {
		return "未设置"
	}
	if iface, err := net.InterfaceByName(name); err == nil {
		return fmt.Sprintf("%s（up=%v）", iface.Name, iface.Flags&net.FlagUp != 0)
	}
	return name + "（尚未创建，开启后由内核建立）"
}

func proxyText(on bool) string {
	if on {
		return "开启（TUN 会将其关闭并记忆）"
	}
	return "关闭"
}
