package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
)

// pageDNS is a settings page, not a resolver console: this mirrors what other
// mihomo clients expose, a place to tune the core's DNS section.
func (a *App) pageDNS(p acrylic.Palette) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("DNS").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("应用级设置，保存后注入当前配置；空字段保留配置原值").Style(s.FontSize(a.fs(12)), s.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := a.panel(p, a.cardOpacity()).Style(s.Padding(a.cardPad()))
	panel.Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("启用 DNS 覆盖").Style(s.FontSize(a.fs(14)), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("关闭时完全沿用配置文件的 dns 段").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
			})
			ui.Spacer()
			acrylic.Checkbox(p, &a.dnsEnable, "启用")
		})

		ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
			acrylic.TextField(p, &a.dnsListen, acrylic.TextFieldOptions{
				Label: "监听地址", Description: "留空沿用配置；例如 127.0.0.1:1053", Width: 240,
			})
			acrylic.TextField(p, &a.dnsFakeIPRange, acrylic.TextFieldOptions{
				Label: "Fake-IP 范围", Description: "Fake-IP 模式的地址池", Width: 240,
			})
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("增强模式").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
		acrylic.SegmentedText(p, &a.dnsModeIdx, "Normal", "Fake-IP")

		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("Nameserver").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
		acrylic.TextField(p, &a.dnsNameservers, acrylic.TextFieldOptions{
			Label: "Nameserver", Description: "主要 DNS；多个地址用逗号或换行分隔", Width: 560,
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("Fallback").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
		acrylic.TextField(p, &a.dnsFallback, acrylic.TextFieldOptions{
			Label: "Fallback DNS", Description: "主 DNS 超时或失败时使用", Width: 560,
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("多个地址用逗号或换行分隔；保存会重启内核。").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))

		ui.Row().Style(s.Gap(10)).Children(func() {
			if acrylic.PrimaryButton(p, "保存并重载", false).Clicked() {
				a.saveDNS()
			}
		})
	})

	effective := a.settings.Get().DNS
	// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Textf("当前：%s · %s · %s", boolLabel(effective.Enable), effective.EnhancedMode, strings.Join(effective.Nameserver, ", ")).
		Style(s.FontSize(11), s.TextColor(p.InkMuted))
}

func boolLabel(v bool) string {
	if v {
		return "已启用"
	}
	return "未启用"
}
