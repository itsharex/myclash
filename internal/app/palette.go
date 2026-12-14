package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
)

type paletteItem struct {
	label string
	hint  string
	run   func()
}

func (a *App) paletteItems() []paletteItem {
	nav := func(label, path string) paletteItem {
		return paletteItem{label: "页面 · " + label, hint: path, run: func() {
			a.setPage(strings.TrimPrefix(path, "/"))
			a.router.Push(path)
		}}
	}
	return []paletteItem{
		nav("概览", "/overview"),
		nav("代理", "/proxies"),
		nav("配置", "/profiles"),
		nav("连接", "/connections"),
		nav("规则", "/rules"),
		nav("日志", "/logs"),
		nav("TUN", "/tun"),
		nav("DNS", "/dns"),
		nav("系统代理", "/sysproxy"),
		nav("覆写", "/override"),
		nav("资源", "/resources"),
		nav("设置", "/settings"),
		{label: "操作 · 启动/停止内核", hint: "", run: func() {
			if a.state.View().Started {
				a.stopCore()
			} else {
				a.startCore()
			}
		}},
		{label: "操作 · 重启内核", hint: "", run: a.restartCore},
		{label: "操作 · 规则模式", hint: "", run: func() { a.applyMode(0) }},
		{label: "操作 · 全局模式", hint: "", run: func() { a.applyMode(1) }},
		{label: "操作 · 直连模式", hint: "", run: func() { a.applyMode(2) }},
		{label: "操作 · 切换系统代理", hint: "", run: func() {
			a.systemProxy = !a.systemProxy
			a.toggleSystemProxy(a.systemProxy)
		}},
		{label: "操作 · 切换 TUN", hint: "", run: func() {
			a.tunEnable = !a.tunEnable
			a.toggleTUN()
		}},
		{label: "操作 · 连通性测试", hint: "", run: a.testSites},
		{label: "操作 · 清空日志", hint: "", run: a.clearLogs},
	}
}

func (a *App) commandPalette(p acrylic.Palette) {
	if !a.paletteOpen {
		return
	}
	q := strings.ToLower(strings.TrimSpace(a.paletteQuery))
	var hits []paletteItem
	for _, item := range a.paletteItems() {
		if q == "" || strings.Contains(strings.ToLower(item.label), q) {
			hits = append(hits, item)
		}
	}
	if a.paletteIndex >= len(hits) {
		a.paletteIndex = 0
	}
	acrylic.Modal(p, &a.paletteOpen, func() {
		ui.Column().Style(s.Width(560), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fs(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("命令面板").Style(s.FontSize(a.fs(16)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a.paletteQuery in a *ui.Signal and pass it
			input := ui.TextInput(&a.paletteQuery).Placeholder("搜索页面或操作").AutoFocus()
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if input.Changed() {
				a.paletteIndex = 0
			}
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			if input.Submitted() && len(hits) > 0 {
				item := hits[a.paletteIndex]
				a.paletteOpen = false
				item.run()
				return
			}
			if len(hits) == 0 {
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("没有匹配的页面或操作。").Style(s.TextColor(p.InkSubtle))
				return
			}
			ui.Column().Style(s.Gap(2)).Children(func() {
				for i, item := range hits {
					item := item
					row := acrylic.Row(p, i == a.paletteIndex)
					row.Children(func() {
						// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.label).Style(s.FontSize(a.fs(12)), s.SingleLine(true), s.Grow(1))
						if item.hint != "" {
							// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(item.hint).Style(s.FontSize(a.fs(10)), s.TextColor(p.InkSubtle))
						}
					})
					if row.Hovered() {
						a.paletteIndex = i
					}
					if row.Clicked() {
						a.paletteOpen = false
						item.run()
					}
				}
			})
			// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("Enter 执行首个结果 · Esc 关闭").Style(s.FontSize(a.fs(10)), s.TextColor(p.InkSubtle))
		})
	})
}
