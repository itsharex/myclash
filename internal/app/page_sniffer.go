package app

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/settings"
	"myclash/internal/ui/widgets"
)

func (a *App) pageSniffer() {
	t := a.theme()
	pageHead(t, "嗅探", "从连接中恢复域名；保存后重启内核")
	errorLine(t, func() string { return a.us.ErrMsg.Get() })

	f := a.snifferForm()
	widgets.Card(t).Style(style.Gap(12), style.Padding(14)).Children(func() {
		ui.Checkbox(f.enable, "启用域名嗅探")
		ui.Row().Style(style.Gap(16), style.Wrap(true)).Children(func() {
			ui.Checkbox(f.forceDNS, "强制 DNS 映射")
			ui.Checkbox(f.override, "覆盖连接地址")
			ui.Checkbox(f.pureIP, "纯 IP 嗅探")
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			f.textField(t, "HTTP 端口", f.http, 160)
			f.textField(t, "TLS 端口", f.tls, 160)
			f.textField(t, "QUIC 端口", f.quic, 160)
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			f.textField(t, "跳过域名", f.skip, 260)
			f.textField(t, "强制域名", f.force, 260)
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			f.textField(t, "跳过源地址", f.skipSrc, 260)
			f.textField(t, "跳过目标地址", f.skipDst, 260)
		})
		ui.PrimaryButton("保存并重载").OnClick(func() { a.saveSniffer(f) })
	})
}

// snifferForm 是一份嗅探表单：一页一份，初值取自当前设置，保存时整体写回。
type snifferForm struct {
	enable, forceDNS, override, pureIP             *ui.Signal[bool]
	http, tls, quic, skip, force, skipSrc, skipDst *ui.Signal[string]
}

func (a *App) snifferForm() snifferForm {
	// 表单把设置读成一次性种子，之后由信号自己走。
	set := a.us.Settings.Peek().Sniffer
	return snifferForm{
		enable:   ui.NewSignal(set.Enable),
		forceDNS: ui.NewSignal(set.ForceDNSMapping),
		override: ui.NewSignal(set.OverrideDestination),
		pureIP:   ui.NewSignal(set.ParsePureIP),
		http:     ui.NewSignal(set.HTTPPorts),
		tls:      ui.NewSignal(set.TLSPorts),
		quic:     ui.NewSignal(set.QUICPorts),
		skip:     ui.NewSignal(set.SkipDomain),
		force:    ui.NewSignal(set.ForceDomain),
		skipSrc:  ui.NewSignal(set.SkipSrc),
		skipDst:  ui.NewSignal(set.SkipDst),
	}
}

// textField 是带标签的输入框：标签在输入框上方，宽度固定，换行时仍成组。
func (f snifferForm) textField(t *ui.Theme, label string, value *ui.Signal[string], width float32) {
	ui.Column().Style(style.Gap(4), style.Width(width)).Children(func() {
		ui.Text(label).Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.TextInput(value)
	})
}

func (a *App) saveSniffer(f snifferForm) {
	if err := a.settings.Update(func(set *settings.Settings) {
		set.Sniffer.Enable = f.enable.Get()
		set.Sniffer.ForceDNSMapping = f.forceDNS.Get()
		set.Sniffer.OverrideDestination = f.override.Get()
		set.Sniffer.ParsePureIP = f.pureIP.Get()
		set.Sniffer.HTTPPorts = f.http.Get()
		set.Sniffer.TLSPorts = f.tls.Get()
		set.Sniffer.QUICPorts = f.quic.Get()
		set.Sniffer.SkipDomain = f.skip.Get()
		set.Sniffer.ForceDomain = f.force.Get()
		set.Sniffer.SkipSrc = f.skipSrc.Get()
		set.Sniffer.SkipDst = f.skipDst.Get()
	}); err != nil {
		a.setError(err)
		return
	}
	if a.us.Started.Get() {
		a.restartCore()
	}
}
