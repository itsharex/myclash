package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
	"myclash/internal/ui/acrylic"
)

var providerColumns = []ui.TableColumn{
	{Title: "名称", Width: 0},
	{Title: "类型", Width: 90},
	{Title: "条目", Width: 80, Align: s.End},
	{Title: "更新时间", Width: 160},
	{Title: "操作", Width: 150, Align: s.End},
}

func (a *App) pageResources(p acrylic.Palette) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("资源").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("代理提供者与规则提供者；Geo 与 Web 面板在 M2 接入").Style(s.FontSize(a.fs(12)), s.TextColor(p.InkSubtle))
	})
	ui.Row().Style(s.Gap(8)).Children(func() {
		if acrylic.Button(p, "刷新", false).Clicked() {
			a.refreshProviders()
		}
	})
	a.errorBar(p)

	ui.Text("代理提供者").Style(s.FontWeight(s.Bold))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(a.proxyProviders) == 0 {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有代理提供者。").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkMuted))
	} else {
		renderProviders(p, &a.proxyProvState, a.proxyProviders, false, a)
	}
	ui.Text("规则提供者").Style(s.FontWeight(s.Bold))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(a.ruleProviders) == 0 {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有规则提供者。").Style(s.FontSize(a.fs(11)), s.TextColor(p.InkMuted))
	} else {
		renderProviders(p, &a.ruleProvState, a.ruleProviders, true, a)
	}
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
func renderProviders(p acrylic.Palette, state *ui.ListState, rows []core.Provider, rules bool, a *App) {
	if len(rows) > 100 {
		rows = rows[:100]
	}
	ui.Column().Style(s.Height(220), s.Background(s.Transparent), s.Radius(8), s.Padding(10), s.Overflow(s.Clip)).Children(func() {
		ui.Table(state, providerColumns, len(rows), func(row, col int) {
			pr := rows[row]
			switch col {
			case 0:
				ui.Text(pr.Name).Style(s.SingleLine(true))
			case 1:
				ui.Text(pr.Type).Style(s.SingleLine(true))
			case 2:
				n := pr.ProxyCount
				if rules {
					n = pr.RuleCount
				}
				ui.Textf("%d", n)
			case 3:
				if pr.UpdatedAt.IsZero() {
					ui.Text("—")
				} else {
					ui.Text(pr.UpdatedAt.Format("2006-01-02 15:04")).Style(s.SingleLine(true))
				}
			case 4:
				if rules {
					if acrylic.Button(p, "更新", false).Clicked() {
						a.updateRuleProvider(pr.Name)
					}
				} else {
					if acrylic.Button(p, "更新", false).Clicked() {
						a.updateProxyProvider(pr.Name)
					}
					if acrylic.Button(p, "健康检查", false).Clicked() {
						a.healthCheckProvider(pr.Name)
					}
				}
			}
		}).Style(s.Grow(1))
	})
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
		})
	}()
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
