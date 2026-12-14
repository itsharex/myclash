package app

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui/command"
)

// paletteItem 是一条应用命令：官方 command.Item 之外还带着要执行的函数。
type paletteItem struct {
	id       string
	label    string
	hint     string
	keywords string
	run      func()
}

func (a *App) paletteItems() []paletteItem {
	nav := func(id, label, path string) paletteItem {
		return paletteItem{id: id, label: "页面 · " + label, hint: path, keywords: strings.TrimPrefix(path, "/") + " " + label, run: func() {
			// 外壳只跟 a.us.Page，setPage 就够了；router 在 1.0 里已不参与导航。
			a.setPage(strings.TrimPrefix(path, "/"))
		}}
	}
	return []paletteItem{
		nav("page/overview", "概览", "/overview"),
		nav("page/proxies", "代理", "/proxies"),
		nav("page/profiles", "配置", "/profiles"),
		nav("page/connections", "连接", "/connections"),
		nav("page/rules", "规则", "/rules"),
		nav("page/logs", "日志", "/logs"),
		nav("page/tun", "TUN", "/tun"),
		nav("page/dns", "DNS", "/dns"),
		nav("page/sysproxy", "系统代理", "/sysproxy"),
		nav("page/override", "覆写", "/override"),
		nav("page/resources", "资源", "/resources"),
		nav("page/settings", "设置", "/settings"),
		{id: "core/toggle", label: "操作 · 启动/停止内核", keywords: "start stop core 启动 停止", run: func() {
			if a.us.Started.Get() {
				a.stopCore()
			} else {
				a.startCore()
			}
		}},
		{id: "core/restart", label: "操作 · 重启内核", keywords: "restart core 重启", run: a.restartCore},
		{id: "mode/rule", label: "操作 · 规则模式", keywords: "mode rule 规则", run: func() { a.applyMode(0) }},
		{id: "mode/global", label: "操作 · 全局模式", keywords: "mode global 全局", run: func() { a.applyMode(1) }},
		{id: "mode/direct", label: "操作 · 直连模式", keywords: "mode direct 直连", run: func() { a.applyMode(2) }},
		{id: "sysproxy/toggle", label: "操作 · 切换系统代理", keywords: "system proxy 系统代理", run: func() {
			a.systemProxy = !a.systemProxy
			a.toggleSystemProxy(a.systemProxy)
		}},
		{id: "tun/toggle", label: "操作 · 切换 TUN", keywords: "tun 切换", run: func() {
			a.tunEnable = !a.tunEnable
			a.toggleTUN()
		}},
		{id: "net/test", label: "操作 · 连通性测试", keywords: "test connectivity 测试", run: a.testSites},
		{id: "logs/clear", label: "操作 · 清空日志", keywords: "clear logs 清空 日志", run: a.clearLogs},
	}
}

// paletteStates 是每个窗口一份的命令面板状态。Open 与 Query 直接用界面状态里的
// 信号，界面其他地方（快捷键、侧栏按钮）打开面板只要 a.us.PaletteOpen.Set(true)。
var paletteStates sync.Map // map[*App]*command.State

func (a *App) paletteState() *command.State {
	if st, ok := paletteStates.Load(a); ok {
		return st.(*command.State)
	}
	st := command.NewState()
	st.Open, st.Query = a.us.PaletteOpen, a.us.PaletteQuery
	st.Label = "命令面板"
	st.Placeholder = "搜索页面或操作"
	st.EmptyText = "没有匹配的页面或操作"
	actual, _ := paletteStates.LoadOrStore(a, st)
	return actual.(*command.State)
}

// paletteCommands 把应用命令摊成官方条目：搜索、上下键与回车都由 ui/command 负责。
func (a *App) paletteCommands() []command.Item {
	list := a.paletteItems()
	items := make([]command.Item, 0, len(list))
	for _, it := range list {
		items = append(items, command.Item{ID: it.id, Title: it.label, Detail: it.hint, Keywords: it.keywords})
	}
	return items
}

// commandPalette 装官方命令面板：视图只调一次，面板常驻，显隐跟着信号。
func (a *App) commandPalette() {
	command.Palette(a.paletteState(), a.paletteCommands(), func(id string) {
		for _, it := range a.paletteItems() {
			if it.id == id {
				it.run()
				return
			}
		}
	})
}
