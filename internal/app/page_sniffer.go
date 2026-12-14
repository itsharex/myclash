package app

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/settings"
	"myclash/internal/ui/acrylic"
)

func (a *App) pageSniffer(p acrylic.Palette) {
	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("嗅探").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("从连接中恢复域名；保存后重启内核").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()))
	panel.Children(func() {
		acrylic.Checkbox(p, &a.sniffEnable, "启用域名嗅探")
		ui.Row().Style(style.Gap(16), style.Wrap(true)).Children(func() {
			acrylic.Checkbox(p, &a.sniffForceDNS, "强制 DNS 映射")
			acrylic.Checkbox(p, &a.sniffOverride, "覆盖连接地址")
			acrylic.Checkbox(p, &a.sniffPureIP, "纯 IP 嗅探")
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			acrylic.TextField(p, &a.sniffHTTP, acrylic.TextFieldOptions{Label: "HTTP 端口", Width: 160})
			acrylic.TextField(p, &a.sniffTLS, acrylic.TextFieldOptions{Label: "TLS 端口", Width: 160})
			acrylic.TextField(p, &a.sniffQUIC, acrylic.TextFieldOptions{Label: "QUIC 端口", Width: 160})
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			acrylic.TextField(p, &a.sniffSkip, acrylic.TextFieldOptions{Label: "跳过域名", Width: 260})
			acrylic.TextField(p, &a.sniffForce, acrylic.TextFieldOptions{Label: "强制域名", Width: 260})
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			acrylic.TextField(p, &a.sniffSkipSrc, acrylic.TextFieldOptions{Label: "跳过源地址", Width: 260})
			acrylic.TextField(p, &a.sniffSkipDst, acrylic.TextFieldOptions{Label: "跳过目标地址", Width: 260})
		})
		if acrylic.PrimaryButton(p, "保存并重载", false).Clicked() {
			a.saveSniffer()
		}
	})
}

func (a *App) saveSniffer() {
	if err := a.settings.Update(func(s *settings.Settings) {
		s.Sniffer.Enable = a.sniffEnable
		s.Sniffer.ForceDNSMapping = a.sniffForceDNS
		s.Sniffer.OverrideDestination = a.sniffOverride
		s.Sniffer.ParsePureIP = a.sniffPureIP
		s.Sniffer.HTTPPorts = a.sniffHTTP
		s.Sniffer.TLSPorts = a.sniffTLS
		s.Sniffer.QUICPorts = a.sniffQUIC
		s.Sniffer.SkipDomain = a.sniffSkip
		s.Sniffer.ForceDomain = a.sniffForce
		s.Sniffer.SkipSrc = a.sniffSkipSrc
		s.Sniffer.SkipDst = a.sniffSkipDst
	}); err != nil {
		a.setError(err)
		return
	}
	if a.state.View().Started {
		a.restartCore()
	}
}
