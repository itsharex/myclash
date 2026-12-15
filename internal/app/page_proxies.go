package app

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
)

// proxyRow 是左栏的一行：一个代理组（Name 为空），或该组里展开的一个节点。
type proxyRow struct {
	Group string
	Name  string
}

// key 是一行的身份。节点用它所在的组限定：同一个节点可以同时出现在多个组
// 里，只用名字会让 ui.List 拿到重复的 key。
func (r proxyRow) key() string {
	if r.Name == "" {
		return r.Group
	}
	return r.Group + "/" + r.Name
}

// proxyRowOf 把 key 拆回一行。
func proxyRowOf(key string) proxyRow {
	if i := strings.IndexByte(key, '/'); i >= 0 {
		return proxyRow{Group: key[:i], Name: key[i+1:]}
	}
	return proxyRow{Group: key}
}

// 左栏的选中集合与详情栏跟着的那一行。选中集合是 ui.List 的 SelectMany 目
// 标；焦点是「最后一次激活」，详情栏读它，免得详情随多选的第一个键乱跳。
var (
	proxySel   = ui.NewSet[string]()
	proxyFocus = ui.NewSignal("")
	proxySort  = ui.NewSignal(0) // 0 名称，1 延迟，2 速度
	proxyView  = ui.NewSignal(0) // 0 卡片网格，1 列表行
	// proxyListEl 是左栏列表本身，"定位当前"要拿它滚动到那一行。
	proxyListEl *ui.ListElement[proxyRow, string]
)

// 延迟、测速、TUN 探测结果都写在 App 的互斥字段里（app_proxy_ops.go 的
// a.delays、speed.go 的 a.speeds、tun_probe.go 的快照），uistate 只发布了组
// 与节点集合、内核与设置，没有对应信号。这一支心跳就是它们的发布通道：只在
// 读它的页面可见时推进，绑定这些值的文本随之重算。等 uistate 补上对应信号，
// 删掉它就是。
var (
	livePulse     = ui.NewSignal(uint64(0))
	livePulseOnce sync.Once
)

func (a *App) startLivePulse() {
	livePulseOnce.Do(func() {
		go func() {
			t := time.NewTicker(time.Second)
			defer t.Stop()
			for range t.C {
				if !a.onPage("proxies") && !a.onPage("tun") {
					continue
				}
				a.updateUI(func() { livePulse.Set(livePulse.Peek() + 1) })
			}
		}()
	})
}

// pageProxies 是代理页：左栏组与节点，右栏选中项的详情。视图只跑一次，名字、
// 延迟、当前节点都是绑定。
func (a *App) pageProxies() {
	t := a.theme()
	a.startLivePulse()

	// 整页必须有界：Column 撑满内容区，中间那一行 Grow 且 MinHeight(0)，
	// 左栏的 List 才有可滚动的剩余高度，而不是被内容撑成无限长。
	ui.Column().Style(s.Gap(12), s.Height(s.Fill), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("代理").Style(s.FontSize(a.fsHead(24)), s.FontWeight(s.Bold), s.TextColor(t.Text))
				ui.Text(func() string {
					return fmt.Sprintf("%d 个代理组 · 在左侧选择节点", len(a.us.Groups.Get()))
				}).Style(s.FontSize(a.fs(12)), s.TextColor(t.TextMuted))
			})
			ui.Spacer()
			ui.SearchField(a.us.ProxySearch).Placeholder("搜索组或节点").Style(s.Width(200))
			ui.Segmented(proxySort, "名称", "延迟", "速度").Label("排序")
			ui.Button(func() string {
				if proxyView.Get() == 0 {
					return "列表"
				}
				return "卡片"
			}).Label("切换展示方式").OnClick(func() { proxyView.Set(1 - proxyView.Peek()) })
			ui.Button("定位当前").Label("定位当前节点").OnClick(func() { a.revealCurrentProxy() })
			ui.Button("刷新").OnClick(func() { a.refreshProxies() })
			ui.Checkbox(a.us.ProxyHideFailed, "隐藏不可用")
			ui.Button("全部测延迟").OnClick(func() {
				for _, group := range a.us.Groups.Peek() {
					a.testGroupDelay(group)
				}
			})
			ui.Button("一键测速").OnClick(func() {
				if group := a.proxySelected().Group; group != "" {
					a.testGroupSpeed(group)
				}
			})
		})

		ui.Show(func() bool { return a.us.ErrMsg.Get() != "" }, func() {
			ui.Text(func() string { return a.us.ErrMsg.Get() }).
				Style(s.FontSize(a.fs(12)), s.TextColor(t.Danger))
		})

		ui.Row().Style(s.Gap(12), s.Align(s.Stretch), s.Grow(1), s.MinHeight(0)).Children(func() {
			a.proxyList(t)
			a.proxyDetail(t)
		})
	})
}

// proxyList 是左栏：组一行，展开的组下面跟它的节点。
func (a *App) proxyList(t *ui.Theme) {
	rows := ui.NewMemoFunc(a.proxyRows, sameProxyRows)
	ui.Column().Style(s.Width(320), s.Height(s.Fill), s.MinHeight(0), s.Padding(6), s.Gap(4),
		s.Radius(t.Radius), s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
		ui.Text("组与节点").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.Padding(2, 6))

		list := ui.List(rows, func(r proxyRow) string { return r.key() }, a.proxyRow(t))
		proxyListEl = list
		list.SelectMany(proxySel)
		list.RowHeight(32)
		list.OnActivate(func(r proxyRow) { a.activateProxyRow(r) })
		list.Style(s.Grow(1), s.MinHeight(0))

		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			ui.Text("没有匹配的组或节点。").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.Padding(4, 6))
		})
	})
}

// proxyRows 折出左栏的行：搜索命中的组被展开，其余跟随 a.us.ProxyExpanded。
func (a *App) proxyRows() []proxyRow {
	q := strings.ToLower(strings.TrimSpace(a.us.ProxySearch.Get()))
	expanded := a.us.ProxyExpanded.Get()
	proxies := a.us.Proxies.Get()
	groups := a.us.Groups.Get()
	byDelay := proxySort.Get() == 1
	if byDelay {
		// 只有按延迟排序时才需要跟着探测结果重建行；按名字排的行不受影响，
		// 不必每秒重算一遍列表。
		livePulse.Get()
	}

	out := make([]proxyRow, 0, len(groups))
	for _, group := range groups {
		proxy, ok := proxies[group]
		if !ok || !proxyGroupMatches(group, proxy, q) {
			continue
		}
		out = append(out, proxyRow{Group: group})
		// 搜索时全部展开：命中一个节点却看不见它没有用。
		if q == "" && !expanded[group] {
			continue
		}
		members := make([]string, 0, len(proxy.All))
		for _, name := range proxy.All {
			if q != "" && !strings.Contains(strings.ToLower(name), q) {
				continue
			}
			members = append(members, name)
		}
		if byDelay {
			sort.SliceStable(members, func(i, j int) bool {
				mi, iok := a.delayFor(members[i])
				mj, jok := a.delayFor(members[j])
				switch {
				case iok != jok:
					return iok
				case iok && mi != mj:
					return mi < mj
				}
				return members[i] < members[j]
			})
		} else {
			sort.Strings(members)
		}
		for _, name := range members {
			out = append(out, proxyRow{Group: group, Name: name})
		}
	}
	return out
}

func proxyGroupMatches(group string, proxy core.Proxy, q string) bool {
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(group), q) || strings.Contains(strings.ToLower(proxy.Now), q) {
		return true
	}
	for _, name := range proxy.All {
		if strings.Contains(strings.ToLower(name), q) {
			return true
		}
	}
	return false
}

func sameProxyRows(a, b []proxyRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// proxyRow 是行的渲染函数。行只造一次，行里的值都是绑定。
func (a *App) proxyRow(t *ui.Theme) func(proxyRow, ui.ListRow) {
	return func(r proxyRow, _ ui.ListRow) {
		if r.Name == "" {
			a.proxyGroupRow(t, r.Group)
			return
		}
		a.proxyNodeRow(t, r)
	}
}

func (a *App) proxyGroupRow(t *ui.Theme, group string) {
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(0, 6)).Children(func() {
		ui.Show(func() bool { return a.us.ProxyExpanded.Peek()[group] },
			func() {
				ui.Text("▾").Style(s.FontSize(a.fs(10)), s.TextColor(t.TextMuted))
			},
			func() {
				ui.Text("▸").Style(s.FontSize(a.fs(10)), s.TextColor(t.TextMuted))
			})
		ui.Text(group).Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.TextColor(t.Text), s.SingleLine(true))
		ui.Spacer()
		ui.Text(func() string {
			livePulse.Get()
			proxy, ok := a.us.Proxies.Peek()[group]
			if !ok {
				return ""
			}
			return proxy.Now
		}).Style(s.FontSize(a.fs(10)), s.TextColor(t.TextMuted), s.SingleLine(true))
	})
}

func (a *App) proxyNodeRow(t *ui.Theme, r proxyRow) {
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(0, 18)).Children(func() {
		ui.Text(r.Name).Style(s.FontSize(a.fs(11)), s.SingleLine(true), s.TextColor(func() s.Color {
			livePulse.Get()
			if a.proxyIsCurrent(r) {
				return t.Accent
			}
			return t.Text
		}))
		ui.Spacer()
		ui.Text(func() string {
			livePulse.Get()
			return a.proxyDelayText(r.Name)
		}).Style(s.FontSize(a.fs(10)), s.TextColor(func() s.Color {
			livePulse.Get()
			return a.proxyDelayColor(t, r.Name)
		}))
	})
}

// proxyIsCurrent 说某行是不是它组里正在用的节点。调用者负责读一次心跳，让它
// 在选择变化后重算。
func (a *App) proxyIsCurrent(r proxyRow) bool {
	proxy, ok := a.us.Proxies.Peek()[r.Group]
	return ok && proxy.Now == r.Name
}

// **activateProxyRow** 是行的动作：选中它；组还顺带展开/收起。
func (a *App) activateProxyRow(r proxyRow) {
	proxyFocus.Set(r.key())
	proxySel.Replace(r.key())
	if r.Name == "" {
		a.toggleProxyGroup(r.Group)
		return
	}
	// 左栏点节点也直接切换：和右侧卡片一致。
	a.selectProxy(r.Group, r.Name)
}

// toggleProxyGroup 改的是「展开」的键集合：a.us.ProxyExpanded 按键集合判断相
// 等，原位改 bool 不会通知任何绑定。
func (a *App) toggleProxyGroup(group string) {
	next := make(map[string]bool, len(a.us.ProxyExpanded.Peek())+1)
	for name := range a.us.ProxyExpanded.Peek() {
		if name != group {
			next[name] = true
		}
	}
	if !a.us.ProxyExpanded.Peek()[group] {
		next[group] = true
	}
	a.us.ProxyExpanded.Set(next)
}

// revealCurrentProxy 展开当前选中项所在的组，列表跟着选中项滚动。
// revealCurrentProxy 定位"当前正在用的节点"：展开它所在的组、把它设为焦点，
// 并把左栏滚到这一行。节点一多，没有这个按钮基本找不到自己在用哪个。
func (a *App) revealCurrentProxy() {
	group := a.proxySelected().Group
	if group == "" {
		groups := a.us.Groups.Peek()
		if len(groups) > 0 {
			group = groups[0]
		}
	}
	if group == "" {
		return
	}
	proxy, ok := a.us.Proxies.Peek()[group]
	if !ok {
		return
	}
	key := group
	if proxy.Now != "" {
		key = group + "/" + proxy.Now
	}

	next := make(map[string]bool, len(a.us.ProxyExpanded.Peek())+1)
	for name := range a.us.ProxyExpanded.Peek() {
		next[name] = true
	}
	next[group] = true
	a.us.ProxyExpanded.Set(next)
	proxyFocus.Set(key)

	// 行是"组 + 展开的节点"，找到 key 之后请列表滚过去（居中）。
	if proxyListEl == nil {
		return
	}
	for i, row := range a.proxyRows() {
		if row.key() == key {
			proxyListEl.ScrollTo(i, s.Center)
			return
		}
	}
}

// proxyDetail 是右栏：选中行的详情。行的种类会变，所以用 ui.Dynamic 重跑。
func (a *App) proxyDetail(t *ui.Theme) {
	ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Padding(14), s.Gap(10),
		s.Radius(t.Radius), s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
		ui.Dynamic(func() {
			// 右栏永远展示"组 + 组里所有节点卡片"：点节点也回到它所在的组，
			// 不做第二层详情，省得点来点去看不到全貌。
			r := a.proxySelected()
			a.proxyGroupDetail(t, r.Group)
		})
	})
}

// proxySelected 是详情栏要看的那一行：焦点优先，没有焦点时取选中集合里的第一
// 个键。
func (a *App) proxySelected() proxyRow {
	livePulse.Get()
	if key := proxyFocus.Get(); key != "" {
		return proxyRowOf(key)
	}
	keys := proxySel.Keys()
	if len(keys) == 0 {
		return proxyRow{}
	}
	return proxyRowOf(keys[0])
}

func (a *App) proxyGroupDetail(t *ui.Theme, group string) {
	if group == "" {
		ui.Text("从左侧选择代理组或节点。").Style(s.FontSize(a.fs(12)), s.TextColor(t.TextMuted))
		return
	}
	current := func() string {
		livePulse.Get()
		return a.us.Proxies.Peek()[group].Now
	}
	nodes := func() []string {
		livePulse.Get()
		proxy, ok := a.us.Proxies.Peek()[group]
		if !ok {
			return nil
		}
		all := append([]string(nil), proxy.All...)
		if a.us.ProxyHideFailed.Get() {
			// 只看还有希望的节点：延迟测出过错误(error)的不再占位置。
			kept := all[:0]
			for _, name := range all {
				if _, failed := a.delayErrFor(name); !failed {
					kept = append(kept, name)
				}
			}
			all = kept
		}
		switch proxySort.Get() {
		case 1: // 延迟
			byDelay := func(name string) int {
				if ms, ok := a.delayFor(name); ok {
					return ms
				}
				return 1 << 30
			}
			sort.SliceStable(all, func(i, j int) bool { return byDelay(all[i]) < byDelay(all[j]) })
		case 2: // 速度
			bySpeed := func(name string) float64 {
				if mbps, ok := a.speedFor(name); ok {
					return -mbps
				}
				return 0
			}
			sort.SliceStable(all, func(i, j int) bool { return bySpeed(all[i]) < bySpeed(all[j]) })
		}
		return all
	}
	ui.Column().Style(s.Gap(10), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(group).Style(s.FontSize(a.fsHead(18)), s.FontWeight(s.Bold), s.TextColor(t.Text), s.SingleLine(true))
			ui.Text(func() string {
				return a.us.Proxies.Peek()[group].Type
			}).Style(s.FontSize(a.fs(10)), s.TextColor(t.TextMuted), s.Padding(2, 6),
				s.Background(t.SurfaceHover), s.Radius(6))
			ui.Spacer()
			ui.Button("测延迟").OnClick(func() { a.testGroupDelay(group) })
			ui.Button("测速当前").OnClick(func() {
				if name := current(); name != "" {
					a.testSpeed(group, name)
				}
			})
		})
		ui.Text(func() string {
			proxy := a.us.Proxies.Get()[group]
			return fmt.Sprintf("当前 %s · %d 个节点", proxy.Now, len(proxy.All))
		}).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.SingleLine(true))

		// 两种展示随时切换：卡片网格（窗口越宽列越多）或紧凑列表行。
		ui.Dynamic(func() {
			// 节点上千时必须虚拟滚动：卡片网格只用于小列表，超过 120 个自动
			// 用 List（只建可见行），否则一次性建几千个卡片会卡死。
			if proxyView.Get() == 0 && len(nodes()) <= 120 {
				// 必须同时有 Grow 和 Fill 高度：只有 Grow 时滚动容器会被内容撑开，
				// 卡片超出面板就被裁掉，滚不动。
				ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(s.Columns(s.RepeatAutoFill(s.Fr(1).Min(300))), s.Gap(10)).Children(func() {
						ui.For(nodes, func(name string) string { return name }, func(name string) {
							a.proxyNodeCard(t, group, name)
						})
					})
				})
				return
			}
			list := ui.List(nodes, func(name string) string { return name }, func(name string, r ui.ListRow) {
				a.proxyNodeCard(t, group, name)
			})
			list.RowHeight(64)
			list.Style(s.Grow(1), s.MinHeight(0))
			list.OnActivate(func(name string) { a.selectProxy(group, name) })
		})
	})
}

// proxyNodeCard 是组里的一个节点卡片：名字、使用中标记、延迟与测速读数，
// 右侧是这一节点自己的动作。
func (a *App) proxyNodeCard(t *ui.Theme, group, name string) {
	current := func() bool {
		livePulse.Get()
		return a.proxyIsCurrent(proxyRow{Group: group, Name: name})
	}
	ui.Row().Style(
		s.Gap(12), s.Align(s.Center), s.Padding(10, 12), s.Radius(t.Radius),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if current() {
				return t.Accent
			}
			return t.Border
		}),
		s.Background(func() s.Color {
			if current() {
				return t.Selection
			}
			return t.SurfaceHover
		}),
		s.Hover(s.BorderColor(t.Accent)),
		s.Cursor(s.CursorPointer),
	).OnClick(func() {
		// 点卡片就是切到这个节点：之前只有列表模式有 OnActivate，卡片点了没反应。
		a.selectProxy(group, name)
	}).Children(func() {
		// 竖着排：名字占满整行并允许换行（长名字不会再被截成 "..."），
		// 读数一行，按钮单独一行右对齐，谁的按钮也不会压到文字。
		ui.Column().Style(s.Gap(6), s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Text(name).Style(s.FontSize(a.fs(13)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					livePulse.Get()
					return a.proxyDelayText(name)
				}).Style(s.FontSize(a.fs(11)), s.SingleLine(true), s.TextColor(func() s.Color {
					livePulse.Get()
					return a.proxyDelayColor(t, name)
				}))
				ui.Text(func() string {
					livePulse.Get()
					return a.proxySpeedText(name)
				}).Style(s.FontSize(a.fs(11)), s.SingleLine(true), s.TextColor(func() s.Color {
					livePulse.Get()
					return a.proxySpeedColor(t, name)
				}))
			})
			ui.Row().Style(s.Gap(6), s.Justify(s.End)).Children(func() {
				ui.Button("测延迟").OnClick(func() { a.testDelay(name) })
				ui.Button("测速").OnClick(func() { a.testSpeed(group, name) })
			})
		})
	})
}

func (a *App) proxyNodeDetail(t *ui.Theme, r proxyRow) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(r.Name).Style(s.FontSize(a.fsHead(18)), s.FontWeight(s.Bold), s.TextColor(t.Text), s.SingleLine(true))
			ui.Show(func() bool {
				livePulse.Get()
				return a.proxyIsCurrent(r)
			}, func() {
				ui.Text("使用中").Style(s.FontSize(a.fs(10)), s.TextColor(t.AccentText), s.Padding(2, 6),
					s.Background(t.Accent), s.Radius(6))
			})
		})
		ui.Text(func() string {
			proxy, ok := a.us.Proxies.Peek()[r.Group]
			if !ok {
				return r.Group
			}
			kind := proxy.Type
			if kind == "" {
				kind = "代理组"
			}
			return fmt.Sprintf("%s · %s", r.Group, kind)
		}).Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))

		ui.Row().Style(s.Gap(18), s.Wrap(true)).Children(func() {
			a.proxyStat(t, "延迟", func() string {
				livePulse.Get()
				return a.proxyDelayText(r.Name)
			}, func() s.Color {
				livePulse.Get()
				return a.proxyDelayColor(t, r.Name)
			})
			a.proxyStat(t, "测速", func() string {
				livePulse.Get()
				return a.proxySpeedText(r.Name)
			}, func() s.Color {
				livePulse.Get()
				return t.Text
			})
		})

		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Button("使用此节点").OnClick(func() { a.selectProxy(r.Group, r.Name) })
			ui.Button("测延迟").OnClick(func() { a.testDelay(r.Name) })
			ui.Button("测速").OnClick(func() { a.testSpeed(r.Group, r.Name) })
		})
	})
}

// proxyStat 是一格「标题 + 绑定值」。
func (a *App) proxyStat(t *ui.Theme, label string, value func() string, color func() s.Color) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(label).Style(s.FontSize(a.fs(10)), s.TextColor(t.TextMuted))
		ui.Text(value).Style(s.FontSize(a.fs(14)), s.FontWeight(s.Bold), s.TextColor(color), s.SingleLine(true))
	})
}

// proxyDelayText 是节点的延迟文字。
func (a *App) proxyDelayText(name string) string {
	if ms, ok := a.delayFor(name); ok {
		return fmt.Sprintf("%d ms", ms)
	}
	if msg, ok := a.delayErrFor(name); ok {
		return msg
	}
	return "—"
}

// proxySpeedText 是节点的测速文字。
func (a *App) proxySpeedText(name string) string {
	if mbps, ok := a.speedFor(name); ok {
		return fmt.Sprintf("%.1f Mbps", mbps)
	}
	if msg, ok := a.speedErrFor(name); ok {
		return msg
	}
	return "未测速"
}

// proxyDelayColor 按延迟分档上色：<100ms 绿、<200ms 黄、更慢红；超时红，
// 没测过保持次要灰。
func (a *App) proxyDelayColor(t *ui.Theme, name string) s.Color {
	ms, ok := a.delayFor(name)
	switch {
	case !ok:
		// 超时、失败、没测过：一律灰，不拿红色制造焦虑。
		return t.TextMuted.Alpha(0.7)
	case ms < 100:
		return t.Success
	case ms < 200:
		return t.Warning
	}
	return t.Danger
}

// proxySpeedColor 按速度分档上色：越快越绿。
func (a *App) proxySpeedColor(t *ui.Theme, name string) s.Color {
	if mbps, ok := a.speedFor(name); ok {
		switch {
		case mbps >= 20:
			return t.Success
		case mbps >= 5:
			return t.Warning
		}
		return t.Danger
	}
	// 测速失败或没测过：灰。
	return t.TextMuted
}
