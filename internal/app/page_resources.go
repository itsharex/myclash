package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
)

var providerColumns = []ui.TableColumn{
	{Title: "名称", Width: 0},
	{Title: "类型", Width: 90},
	{Title: "条目", Width: 80, Align: s.End},
	{Title: "更新时间", Width: 160},
	{Title: "操作", Width: 150, Align: s.End},
}

// 提供者列表由工作线程枚举，经 updateUI 发布成两支信号：表格只绑定它们。
var (
	proxyProviderRows = ui.NewSignalFunc([]core.Provider(nil), sameProviders)
	ruleProviderRows  = ui.NewSignalFunc([]core.Provider(nil), sameProviders)
)

func sameProviders(a, b []core.Provider) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Type != b[i].Type ||
			a[i].ProxyCount != b[i].ProxyCount || a[i].RuleCount != b[i].RuleCount ||
			!a[i].UpdatedAt.Equal(b[i].UpdatedAt) {
			return false
		}
	}
	return true
}

// pageResources 是资源页：代理提供者与规则提供者各一张表。
func (a *App) pageResources() {
	t := a.theme()

	ui.Column().Style(s.Gap(12), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("资源").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold), s.TextColor(t.Text))
				ui.Text("代理提供者与规则提供者：手动更新，或对节点做一次健康检查").
					Style(s.FontSize(a.fs(12)), s.TextColor(t.TextMuted))
			})
			ui.Spacer()
			ui.Button("刷新").OnClick(func() { a.refreshProviders() })
		})

		ui.Show(func() bool { return a.us.ErrMsg.Get() != "" }, func() {
			ui.Text(func() string { return a.us.ErrMsg.Get() }).
				Style(s.FontSize(a.fs(12)), s.TextColor(t.Danger))
		})

		ui.Column().Style(s.Gap(10), s.Padding(14), s.Radius(t.Radius), s.Grow(1), s.MinHeight(0),
			s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
			ui.Text("代理提供者").Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Show(func() bool { return len(proxyProviderRows.Get()) == 0 }, func() {
				ui.Text("没有代理提供者。").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
			})
			ui.Show(func() bool { return len(proxyProviderRows.Get()) > 0 }, func() {
				a.providerTable(t, func() []core.Provider { return proxyProviderRows.Get() }, false)
			})
		})

		// 两张卡各自撑满一半高度：表格自己滚动，页面不留空。
		ui.Column().Style(s.Gap(10), s.Padding(14), s.Radius(t.Radius), s.Grow(1), s.MinHeight(0),
			s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
			ui.Text("规则提供者").Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Show(func() bool { return len(ruleProviderRows.Get()) == 0 }, func() {
				ui.Text("没有规则提供者。").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
			})
			ui.Show(func() bool { return len(ruleProviderRows.Get()) > 0 }, func() {
				a.providerTable(t, func() []core.Provider { return ruleProviderRows.Get() }, true)
			})
		})
	})
}

// providerTable 是提供者的表格：行按名字做差量，单元格里的值都是绑定的。
func (a *App) providerTable(t *ui.Theme, rows func() []core.Provider, rules bool) {
	table := ui.Table(rows, func(p core.Provider) string { return p.Name }, providerColumns,
		func(p core.Provider, col int) {
			switch col {
			case 0:
				ui.Text(p.Name).Style(s.FontSize(a.fs(11)), s.TextColor(t.Text), s.SingleLine(true))
			case 1:
				ui.Text(p.Type).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.SingleLine(true))
			case 2:
				count := p.ProxyCount
				if rules {
					count = p.RuleCount
				}
				ui.Textf("%d", count).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
			case 3:
				if p.UpdatedAt.IsZero() {
					ui.Text("—").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
					return
				}
				ui.Text(p.UpdatedAt.Format("2006-01-02 15:04")).
					Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.SingleLine(true))
			case 4:
				ui.Row().Style(s.Gap(6)).Children(func() {
					if rules {
						ui.Button("更新").OnClick(func() { a.updateRuleProvider(p.Name) })
						return
					}
					ui.Button("更新").OnClick(func() { a.updateProxyProvider(p.Name) })
					ui.Button("健康检查").OnClick(func() { a.healthCheckProvider(p.Name) })
				})
			}
		})
	table.RowHeight(34)
	table.Style(s.Grow(1), s.MinHeight(0))
}

func (a *App) refreshProviders() {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	a.mu.Lock()
	gen := a.coreGen
	a.mu.Unlock()
	go func() {
		proxies, err := client.ProxyProviders(a.ctx)
		if err != nil {
			a.setError(err)
			return
		}
		rules, err := client.RuleProviders(a.ctx)
		if err != nil {
			a.setError(err)
			return
		}
		a.updateUI(func() {
			a.mu.Lock()
			stale := a.coreGen != gen
			a.mu.Unlock()
			if stale {
				return
			}
			a.proxyProviders = proxies
			a.ruleProviders = rules
			proxyProviderRows.Set(limitProviders(proxies))
			ruleProviderRows.Set(limitProviders(rules))
		})
	}()
}

// limitProviders 给表格一个上限：几千行的表既没人看，也让差量变慢。
func limitProviders(rows []core.Provider) []core.Provider {
	if len(rows) > 100 {
		return rows[:100]
	}
	return rows
}

func (a *App) updateProxyProvider(name string) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	go func() {
		if err := client.UpdateProxyProvider(a.ctx, name); err != nil {
			a.setError(err)
			return
		}
		a.refreshProviders()
	}()
}

func (a *App) updateRuleProvider(name string) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	go func() {
		if err := client.UpdateRuleProvider(a.ctx, name); err != nil {
			a.setError(err)
			return
		}
		a.refreshProviders()
	}()
}

func (a *App) healthCheckProvider(name string) {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	go func() {
		if err := client.HealthCheckProvider(a.ctx, name); err != nil {
			a.setError(err)
			return
		}
		a.updateUI(func() {
			a.mu.Lock()
			a.status = fmt.Sprintf("%s 健康检查完成", name)
			a.mu.Unlock()
		})
	}()
}
