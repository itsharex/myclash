package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
)

func (a *App) pageSysProxy(p acrylic.Palette) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("系统代理").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("写入当前用户的系统代理设置；退出时恢复原值").Style(s.FontSize(a.fs(12)), s.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	card := a.panel(p, a.cardOpacity()).Style(s.Padding(a.cardPad()))
	card.Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("代理方式").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
		if seg := acrylic.SegmentedText(p, &a.proxyModeIdx, "手动", "PAC"); seg.Changed() {
			a.applyProxyMode()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.proxyModeIdx == 1 {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("PAC 由本机 127.0.0.1 提供，按绕过列表和 mixed 端口生成。").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
			if a.pacURL != "" {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("PAC："+a.pacURL).Style(s.FontSize(a.fs(11)), s.TextColor(p.InkMuted), s.SingleLine(true))
			}
		}
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("启用系统代理").Style(s.FontSize(a.fs(15)), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("127.0.0.1:%d", a.settings.Get().Core.MixedPort).Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
			})
			ui.Spacer()
			if acrylic.Checkbox(p, &a.systemProxy, "启用").Changed() {
				a.toggleSystemProxy(a.systemProxy)
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("绕过列表："+strings.Join(a.settings.Get().Proxy.Bypass, "；")).Style(s.FontSize(a.fs(11)), s.TextColor(p.InkMuted))
		acrylic.TextField(p, &a.bypass, acrylic.TextFieldOptions{
			Label: "绕过列表（分号分隔）", FillWidth: true,
		})
		if acrylic.Button(p, "保存绕过列表", false).Clicked() {
			a.saveBypass()
		}
		if a.proxyOwned {
			if acrylic.Button(p, "还原原设置", false).Clicked() {
				a.restoreSystemProxy()
			}
		}
	})

	// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("Windows 使用 WinINet；macOS 使用 networksetup；Linux 使用 GNOME gsettings。其他桌面环境会提示不支持。").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
}
