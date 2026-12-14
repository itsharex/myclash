package app

import (
	"errors"
	"fmt"
	"net"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
	"myclash/internal/settings"
	"myclash/internal/ui/acrylic"
)

func (a *App) pageTUN(p acrylic.Palette) {
	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("TUN").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("虚拟网卡接管全局流量；开启需要管理员权限").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	card := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()))
	card.Children(func() {
		// The checkbox reflects what is actually in effect, not the stored
		// preference. Without elevation the preference can be true while no
		// adapter exists, and a checked box then claims a tunnel that is not
		// there. Clicking it in that state goes through the elevation path.
		tunOn := a.tunActive()
		label := "启用 TUN"
		if a.tunEnable && !tunOn {
			label = "启用 TUN（需要管理员权限）"
		}
		if acrylic.Checkbox(p, &tunOn, label).Changed() {
			if !tunOn && a.tunEnable {
				a.tunEnable = false
				a.saveTUN()
				a.cleanupTunAdapterAsync("关闭 TUN")
			} else {
				a.tunEnable = true
				a.toggleTUN()
			}
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("栈").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		stack := acrylic.SegmentedText(p, &a.tunStackIdx, "System", "GVisor", "Mixed", "Mips")
		if stack.Changed() {
			a.saveTUN()
		}
		ui.Row().Style(style.Gap(12)).Children(func() {
			acrylic.TextField(p, &a.tunDevice, acrylic.TextFieldOptions{Label: "网卡名", Width: 280})
			mtuValue := fmt.Sprint(a.tunMTU)
			acrylic.TextField(p, &mtuValue, acrylic.TextFieldOptions{Label: "MTU", Width: 120})
			if n := atoiSafe(mtuValue); n > 0 && n != a.tunMTU {
				a.tunMTU = n
				a.saveTUN()
			}
		})
		ui.Row().Style(style.Gap(18), style.Wrap(true)).Children(func() {
			if acrylic.Checkbox(p, &a.tunAutoRoute, "自动路由").Changed() {
				a.saveTUN()
			}
			if acrylic.Checkbox(p, &a.tunStrictRoute, "严格路由").Changed() {
				a.saveTUN()
			}
			if acrylic.Checkbox(p, &a.tunDNSHijack, "DNS 劫持").Changed() {
				a.saveTUN()
			}
			if acrylic.Checkbox(p, &a.tunAutoDetect, "自动探测接口").Changed() {
				a.saveTUN()
			}
		})
		ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
			if acrylic.PrimaryButton(p, "保存并重启内核", false).Clicked() {
				a.saveTUN()
				if a.tunEnable && !platform.IsElevated() {
					a.setError(errors.New("TUN 需要管理员权限：请关闭 myclash 后右键「以管理员身份运行」"))
					return
				}
				if a.state.View().Started {
					a.restartCore()
				}
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("TUN 需要管理员权限。程序清单已声明需要管理员权限：双击或从开始菜单启动时会请求一次 UAC 确认（UAC 调到最低档则静默通过），之后每次运行都带管理员权限。关闭 TUN 或退出应用时会删除虚拟网卡。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
	})

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	diag := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()))
	diag.Children(func() {
		ui.Text("诊断").Style(style.FontWeight(style.Bold))
		a.tunDiagRow(p, "权限", elevationText())
		a.tunDiagRow(p, "协议栈", tunStacks[clampIdx(a.tunStackIdx, len(tunStacks))])
		kind, failure := a.tunFailureSnapshot()
		switch {
		case !a.tunEnable:
			a.tunDiagRow(p, "TUN", "未开启")
		case !platform.IsElevated():
			a.tunDiagRow(p, "TUN", "未生效（"+elevationShort()+"）")
		case a.state.View().Started && a.tunAdapterSnapshot().Found:
			a.tunDiagRow(p, "TUN", "已生效（虚拟网卡在运行）")
		case a.state.View().Started && kind != tunFailureNone:
			a.tunDiagRow(p, "TUN", "创建失败（"+tunFailureShort(kind)+"）")
		case a.state.View().Started:
			// The core is up but no adapter and no reported cause: still do not
			// claim TUN works.
			a.tunDiagRow(p, "TUN", "未生效（没有虚拟网卡）")
		default:
			a.tunDiagRow(p, "TUN", "已开启，等内核启动")
		}
		a.tunDiagRow(p, "内核", startedText(a.state.View().Started))
		if probe := a.tunAdapterSnapshot(); probe.Found {
			a.tunDiagRow(p, "网卡", probe.summary(a.tunDevice))
		} else if a.tunEnable && !platform.IsElevated() {
			a.tunDiagRow(p, "网卡", "尚未创建（提权后才会有）")
		} else if !a.tunEnable {
			a.tunDiagRow(p, "网卡", "已关闭，不占用系统网卡")
		} else {
			a.tunDiagRow(p, "网卡", probe.summary(a.tunDevice))
		}
		a.tunDiagRow(p, "系统代理", proxyText(a.systemProxy))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.tunEnable && !platform.IsElevated() {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("当前进程没有管理员权限，TUN 无法创建虚拟网卡。请关闭 myclash，右键「以管理员身份运行」后重新开启 TUN。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if probe := a.tunAdapterSnapshot(); a.tunActive() && a.state.View().Started && probe.Checked && !probe.Found {
			// The classified cause is already a full sentence; without one,
			// explainTUNFailure states what is known and where to look.
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(failure).Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger))
		}
		a.tunDeviceSection(p)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.scriptOverridesTun() {
			// The old sentence claimed the script overrides everything. That is
			// true for the routing shape (stack, hijack list, route flags) but not
			// for the adapter identity: enable, device and mtu are re-asserted
			// after the script, because a device the app cannot name is a device
			// it cannot manage. Say exactly that.
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("覆写脚本里设置了 tun 段：协议栈、劫持与路由选项以脚本为准；开关、网卡名和 MTU 由本应用保证，脚本改了也不生效。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if probe := a.tunAdapterSnapshot(); probe.Found && probe.Name != a.tunDevice {
			// The script or mihomo picked a different name than the one in the box.
			// Saying so avoids the "我改了名字怎么没生效" confusion.
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("实际网卡名是「"+probe.Name+"」，不是设置的「"+a.tunDevice+"」。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		}
	})
}

func (a *App) tunDiagRow(p acrylic.Palette, label, value string) {
	ui.Row().Style(style.Gap(10)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle), style.Width(90))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(value).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
	})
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
