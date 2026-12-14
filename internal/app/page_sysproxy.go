package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/settings"
)

// 系统代理页的编辑缓冲：开关与模式一改就生效，绕过列表要按保存。
var (
	sysProxyOnSig     = ui.NewSignal(false)
	sysProxyModeSig   = ui.NewSignal(0) // 0 手动，1 PAC
	sysProxyBypassSig = ui.NewSignal("")
)

func (a *App) pageSysProxy() {
	t := a.theme()
	a.seedSysProxyForm()
	a.watchSysProxyForm()

	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text("系统代理").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Text("写入当前用户的系统代理设置；退出时恢复原值").
				Style(s.FontSize(a.fs(12)), s.TextColor(t.TextMuted))
		})

		ui.Show(func() bool { return a.us.ErrMsg.Get() != "" }, func() {
			ui.Text(func() string { return a.us.ErrMsg.Get() }).
				Style(s.FontSize(a.fs(12)), s.TextColor(t.Danger))
		})

		ui.Column().Style(s.Gap(12), s.Padding(14), s.Radius(t.Radius),
			s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					ui.Text("启用系统代理").Style(s.FontSize(a.fs(14)), s.FontWeight(s.Bold), s.TextColor(t.Text))
					ui.Text(func() string {
						return fmt.Sprintf("127.0.0.1:%d", a.us.Settings.Get().Core.MixedPort)
					}).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
				})
				ui.Switch(sysProxyOnSig, "")
			})

			ui.Form(func() {
				ui.Field("模式", func() {
					ui.Segmented(sysProxyModeSig, "手动", "PAC")
				})
				ui.Field("绕过列表", func() {
					ui.TextInput(sysProxyBypassSig).Placeholder("localhost; 127.*; 10.*")
				})
			})

			ui.Show(func() bool { return sysProxyModeSig.Get() == 1 }, func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("PAC 由本机 127.0.0.1 提供，按绕过列表和 mixed 端口生成。").
						Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
					ui.Show(func() bool { return a.pacURL != "" }, func() {
						ui.Text(func() string { return "PAC：" + a.pacURL }).
							Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.SingleLine(true))
					})
				})
			})

			ui.Text(func() string {
				bypass := a.us.Settings.Get().Proxy.Bypass
				if len(bypass) == 0 {
					return "当前没有绕过列表"
				}
				return "当前绕过：" + strings.Join(bypass, "；")
			}).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))

			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Button("保存绕过列表").OnClick(func() { a.applySysProxyForm() })
				ui.Show(func() bool { return a.us.Settings.Get().Proxy.SystemEnabled }, func() {
					ui.Button("还原原设置").OnClick(func() { a.restoreSystemProxy() })
				})
			})
		})

		ui.Text("Windows 使用 WinINet；macOS 使用 networksetup；Linux 使用 GNOME gsettings。其他桌面环境会提示不支持。").
			Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
	})
}

// sysProxyFormSnapshot 是表单对上的一份设置，只比它自己关心的字段：设置每秒
// 会被重新发布一次，只有真的变了才该覆盖用户正在写的表单。
type sysProxyFormSnapshot struct {
	on     bool
	mode   int
	bypass string
}

func sysProxySnapshotOf(set settings.Settings) sysProxyFormSnapshot {
	mode := 0
	if strings.EqualFold(set.Proxy.Mode, "pac") {
		mode = 1
	}
	return sysProxyFormSnapshot{
		on:     set.Proxy.SystemEnabled,
		mode:   mode,
		bypass: strings.Join(set.Proxy.Bypass, "; "),
	}
}

// seedSysProxyForm 把设置接进编辑缓冲：进页先种一次，之后设置真变了才同步。
func (a *App) seedSysProxyForm() {
	ui.Watch(func() sysProxyFormSnapshot { return sysProxySnapshotOf(a.us.Settings.Get()) },
		func(v, prev sysProxyFormSnapshot) {
			if v == prev {
				return
			}
			sysProxyOnSig.Set(v.on)
			sysProxyModeSig.Set(v.mode)
			sysProxyBypassSig.Set(v.bypass)
		})
}

// watchSysProxyForm 把开关和模式接到动作上：它们一改就写注册表/系统设置。
func (a *App) watchSysProxyForm() {
	ui.Watch(func() bool { return sysProxyOnSig.Get() }, func(v, _ bool) {
		if v == a.us.Settings.Peek().Proxy.SystemEnabled {
			return
		}
		a.toggleSystemProxy(v)
	})
	ui.Watch(func() int { return sysProxyModeSig.Get() }, func(v, _ int) {
		if v == a.proxyModeIdx {
			return
		}
		a.proxyModeIdx = v
		a.applyProxyMode()
	})
}

// applySysProxyForm 保存绕过列表。
func (a *App) applySysProxyForm() {
	a.bypass = strings.TrimSpace(sysProxyBypassSig.Peek())
	if a.proxyModeIdx != sysProxyModeSig.Peek() {
		a.proxyModeIdx = clampIdx(sysProxyModeSig.Peek(), 2)
	}
	a.saveBypass()
	a.invalidate()
}
