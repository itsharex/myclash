package app

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/i18n"
	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/icons"
)

func (a *App) sidebar(p acrylic.Palette) {
	if a.monochromeIcons {
		a.monoSidebar(p)
		return
	}
	// TODO(mygo 1.0): ui.Sidebar takes a signal in 1.0, not a pointer: keep a.side in a *ui.Signal and pass it
	// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	sb := ui.Sidebar(&a.side, func() {
		ui.SidebarSection(i18n.T("主", "Main"), nil, func() {
			ui.SidebarItem("overview", icons.Gauge, i18n.T("概览", "Overview"))
			ui.SidebarItem("proxies", icons.Waypoints, i18n.T("代理", "Proxies"))
			ui.SidebarItem("profiles", icons.Layers, i18n.T("配置", "Profiles"))
		})
		ui.SidebarSection(i18n.T("运行", "Runtime"), nil, func() {
			ui.SidebarItem("connections", icons.Activity, i18n.T("连接", "Connections"))
			ui.SidebarItem("traffic", icons.Gauge, i18n.T("流量", "Traffic"))
			ui.SidebarItem("rules", icons.ListTree, i18n.T("规则", "Rules"))
			ui.SidebarItem("logs", icons.ScrollText, i18n.T("日志", "Logs"))
		})
		ui.SidebarSection(i18n.T("网络", "Network"), nil, func() {
			ui.SidebarItem("tun", icons.ShieldCheck, i18n.T("TUN", "TUN"))
			ui.SidebarItem("dns", icons.Waypoints, i18n.T("DNS", "DNS"))
			ui.SidebarItem("sniffer", icons.ScrollText, i18n.T("嗅探", "Sniffing"))
			ui.SidebarItem("sysproxy", icons.ShieldCheck, i18n.T("系统代理", "System proxy"))
		})
		ui.SidebarSection(i18n.T("工具", "Tools"), nil, func() {
			ui.SidebarItem("override", icons.Layers, i18n.T("覆写", "Override"))
			ui.SidebarItem("resources", icons.Server, i18n.T("资源", "Resources"))
			if runtime.GOOS == "windows" {
				ui.SidebarItem("uwp", icons.ShieldCheck, i18n.T("UWP 回环", "UWP loopback"))
			}
		})
		ui.SidebarSection(i18n.T("系统", "System"), nil, func() {
			ui.SidebarItem("settings", icons.Settings, i18n.T("设置", "Settings"))
		})
	}).Style(s.Width(232), s.Background(s.Transparent), s.BorderColor(p.Hairline), s.BorderWidth(0, 1, 0, 0))
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if sb.Changed() {
		a.router.Push("/" + a.side)
	}
}

type navItem struct {
	id, label string
	icon      *ui.SVG
}

func (a *App) monoSidebar(p acrylic.Palette) {
	sections := []struct {
		title string
		items []navItem
	}{
		{i18n.T("主", "Main"), []navItem{
			{"overview", i18n.T("概览", "Overview"), icons.Gauge},
			{"proxies", i18n.T("代理", "Proxies"), icons.Waypoints},
			{"profiles", i18n.T("配置", "Profiles"), icons.Layers},
		}},
		{i18n.T("运行", "Runtime"), []navItem{
			{"connections", i18n.T("连接", "Connections"), icons.Activity},
			{"traffic", i18n.T("流量", "Traffic"), icons.Gauge},
			{"rules", i18n.T("规则", "Rules"), icons.ListTree},
			{"logs", i18n.T("日志", "Logs"), icons.ScrollText},
		}},
		{i18n.T("网络", "Network"), []navItem{
			{"tun", i18n.T("TUN", "TUN"), icons.ShieldCheck},
			{"dns", i18n.T("DNS", "DNS"), icons.Waypoints},
			{"sniffer", i18n.T("嗅探", "Sniffing"), icons.ScrollText},
			{"sysproxy", i18n.T("系统代理", "System proxy"), icons.ShieldCheck},
		}},
		{i18n.T("工具", "Tools"), []navItem{
			{"override", i18n.T("覆写", "Override"), icons.Layers},
			{"resources", i18n.T("资源", "Resources"), icons.Server},
			{"uwp", i18n.T("UWP 回环", "UWP loopback"), icons.ShieldCheck},
		}},
		{i18n.T("系统", "System"), []navItem{
			{"settings", i18n.T("设置", "Settings"), icons.Settings},
		}},
	}
	// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(232), s.NoShrink(true), s.Background(s.Transparent), s.BorderColor(p.Hairline), s.BorderWidth(0, 1, 0, 0)).Children(func() {
		for _, section := range sections {
			// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(section.title).Style(s.FontSize(a.fs(10)), s.TextColor(p.InkTertiary), s.Padding(8, 10, 2, 10))
			for _, item := range section.items {
				item := item
				selected := a.side == item.id
				row := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(7, 10), s.Radius(7), s.Cursor(s.CursorPointer))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if selected {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(p.WashSelected)
				} else if row.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(p.WashHover)
				}
				row = acrylic.Fade(row)
				row.Children(func() {
					color := p.InkSubtle
					if selected {
						color = p.Ink
					}
					acrylic.Icon(item.icon, 16, color)
					// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(item.label).Style(s.TextColor(color))
				})
				row.OnClick(func() {
					a.setPage(item.id)
					a.router.Push("/" + item.id)
				})
			}
		}
	})
}
