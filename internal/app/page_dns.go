package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/settings"
)

// DNS 表单的编辑缓冲：值来自已保存的设置，按下保存才写回去。
var (
	dnsEnableSig   = ui.NewSignal(false)
	dnsListenSig   = ui.NewSignal("")
	dnsFakeIPSig   = ui.NewSignal("")
	dnsNSSig       = ui.NewSignal("")
	dnsFallbackSig = ui.NewSignal("")
	dnsModeSig     = ui.NewSignal(0) // 0 normal，1 fake-ip
)

// pageDNS is a settings page, not a resolver console: this mirrors what other
// mihomo clients expose, a place to tune the core's DNS section.
func (a *App) pageDNS() {
	t := a.theme()
	a.seedDNSForm()

	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text("DNS").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Text("应用级设置，保存后注入当前配置；空字段保留配置原值").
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
					ui.Text("启用 DNS 覆盖").Style(s.FontSize(a.fs(14)), s.FontWeight(s.Bold), s.TextColor(t.Text))
					ui.Text("关闭时完全沿用配置文件的 dns 段").
						Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
				})
				ui.Switch(dnsEnableSig, "")
			})

			ui.Form(func() {
				ui.Field("监听地址", func() {
					ui.TextInput(dnsListenSig).Placeholder("127.0.0.1:1053")
				})
				ui.Field("Fake-IP 范围", func() {
					ui.TextInput(dnsFakeIPSig).Placeholder("198.18.0.1/16")
				})
				ui.Field("增强模式", func() {
					ui.Segmented(dnsModeSig, "Normal", "Fake-IP")
				})
				ui.Field("主 DNS", func() {
					ui.TextInput(dnsNSSig).Placeholder("223.5.5.5, 119.29.29.29")
				})
				ui.Field("备用 DNS", func() {
					ui.TextInput(dnsFallbackSig).Placeholder("留空表示不设置")
				})
			})

			ui.Text("多个地址用逗号或空格分隔；保存后内核会按新设置重启").
				Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))

			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Button("保存并应用").OnClick(func() { a.applyDNSForm() })
				ui.Button("刷新编辑值").OnClick(func() {
					snap := dnsSnapshotOf(a.us.Settings.Peek())
					dnsEnableSig.Set(snap.enable)
					dnsListenSig.Set(snap.listen)
					dnsFakeIPSig.Set(snap.fakeIP)
					dnsNSSig.Set(snap.nameserver)
					dnsFallbackSig.Set(snap.fallback)
					dnsModeSig.Set(snap.mode)
				})
			})
		})
	})
}

// dnsFormSnapshot 是编辑缓冲对上的一份设置，只比它自己关心的字段：设置每秒
// 会被重新发布一次，只有真的变了才该覆盖用户正在写的表单。
type dnsFormSnapshot struct {
	enable         bool
	listen, fakeIP string
	nameserver     string
	fallback       string
	mode           int
}

func dnsSnapshotOf(set settings.Settings) dnsFormSnapshot {
	mode := 0
	if strings.EqualFold(set.DNS.EnhancedMode, "fake-ip") {
		mode = 1
	}
	return dnsFormSnapshot{
		enable:     set.DNS.Enable,
		listen:     set.DNS.Listen,
		fakeIP:     set.DNS.FakeIPRange,
		nameserver: strings.Join(set.DNS.Nameserver, ", "),
		fallback:   strings.Join(set.DNS.Fallback, ", "),
		mode:       mode,
	}
}

// seedDNSForm 把设置接进编辑缓冲：进页时先种一次（设置还没发布也不要紧，发布
// 到达时这一支会再种），之后设置真变了才同步。
func (a *App) seedDNSForm() {
	ui.Watch(func() dnsFormSnapshot { return dnsSnapshotOf(a.us.Settings.Get()) }, func(v, prev dnsFormSnapshot) {
		if v == prev {
			return
		}
		dnsEnableSig.Set(v.enable)
		dnsListenSig.Set(v.listen)
		dnsFakeIPSig.Set(v.fakeIP)
		dnsNSSig.Set(v.nameserver)
		dnsFallbackSig.Set(v.fallback)
		dnsModeSig.Set(v.mode)
	})
}

// applyDNSForm 把表单写回 App 的编辑字段，交给 saveDNS 落盘并按需重启内核。
func (a *App) applyDNSForm() {
	a.dnsEnable = dnsEnableSig.Peek()
	a.dnsListen = strings.TrimSpace(dnsListenSig.Peek())
	a.dnsFakeIPRange = strings.TrimSpace(dnsFakeIPSig.Peek())
	a.dnsNameservers = strings.TrimSpace(dnsNSSig.Peek())
	a.dnsFallback = strings.TrimSpace(dnsFallbackSig.Peek())
	a.dnsModeIdx = clampIdx(dnsModeSig.Peek(), 2)
	a.saveDNS()
	a.invalidate()
}
