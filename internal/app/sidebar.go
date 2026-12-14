package app

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/i18n"
	"myclash/internal/ui/icons"
)

// sidebar is the navigation: the official ui.Sidebar writes the page it chose
// to a.us.Page, and the shell follows that signal with ui.DynamicOn.
func (a *App) sidebar() {
	t := a.theme()
	ui.Sidebar(a.us.Page, func() {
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
			ui.SidebarItem("tun", icons.ShieldCheck, "TUN")
			ui.SidebarItem("dns", icons.Waypoints, "DNS")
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
	}).Label(i18n.T("导航", "Navigation")).Style(
		s.Width(232), s.NoShrink(true),
		// 侧栏比内容区多半透明的一层，和卡片拉开一点层次，又不挡住窗后材质。
		s.Background(t.SurfaceHover.Alpha(0.5)),
		s.BorderColor(t.Border), s.BorderWidth(0, 1, 0, 0),
	)
	// The sidebar only writes the signal. side/activePage are the mirror the
	// background goroutines read, so it is updated here, on the UI thread.
	ui.Effect(func() { a.setPage(a.us.Page.Get()) })
}
