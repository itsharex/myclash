package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
	"myclash/internal/ui/acrylic"
)

// pageProxies shows every group as a panel and every member as a compact
// card. A card selects the node; the group header tests or sorts the whole
// group instead of making the user click each member.
func (a *App) pageProxies(p acrylic.Palette) {
	s := a.state.View()
	opacity := a.cardOpacity()
	ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ui.Column().Style(style.Gap(2)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("代理").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d 个代理组 · 点击节点卡片切换", len(s.Groups)).Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
		})
		ui.Spacer()
		acrylic.SearchField(p, &a.proxySearch, "搜索组或节点")
		sortSeg := acrylic.SegmentedText(p, &a.proxySortIdx, "名称", "延迟", "测速")
		_ = sortSeg
		colSeg := acrylic.SegmentedText(p, &a.proxyColsIdx, "2列", "3列", "4列", "自动")
		_ = colSeg
		if acrylic.Button(p, "刷新", false).Clicked() {
			a.refreshProxies()
		}
		if acrylic.Button(p, "定位当前", false).Clicked() {
			if group, _, ok := a.currentNode(s); ok {
				a.proxyExpanded[group] = true
				a.scrollProxyGroup = group
				a.invalidate()
			}
		}
		if acrylic.Button(p, "全部测延迟", false).Clicked() {
			for _, group := range proxyGroups(s) {
				a.testGroupDelay(group)
			}
		}
	})
	a.errorBar(p)

	groups := proxyGroups(s)
	if a.proxyLastSearch != a.proxySearch {
		a.proxyLastSearch = a.proxySearch
		if a.proxySearch != "" {
			for _, g := range groups {
				a.proxyExpanded[g] = true
			}
		}
	}
	if a.proxySearch != "" {
		q := strings.ToLower(a.proxySearch)
		filtered := make([]string, 0, len(groups))
		for _, g := range groups {
			proxy := s.Proxies[g]
			match := strings.Contains(strings.ToLower(g), q) || strings.Contains(strings.ToLower(proxy.Now), q)
			if !match {
				for _, member := range proxy.All {
					if strings.Contains(strings.ToLower(member), q) {
						match = true
						break
					}
				}
			}
			if match {
				filtered = append(filtered, g)
			}
		}
		groups = filtered
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(groups) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有匹配的代理组。启动内核并载入包含 proxies 的配置后显示。").Style(style.TextColor(p.InkMuted))
		return
	}

	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, group := range groups {
		g := s.Proxies[group]
		expanded := a.proxyExpanded[group]
		// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := a.panel(p, opacity).Style(style.Padding(a.cardPad()))
		if a.scrollProxyGroup == group {
			a.scrollProxyGroup = ""
			card = card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center, Animation: &ui.Smooth})
		}
		card.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
				label := "展开"
				if expanded {
					label = "收起"
				}
				if acrylic.Button(p, label, false).Clicked() {
					a.proxyExpanded[group] = !expanded
				}
				// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(group).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold), style.SingleLine(true))
				acrylic.Chip(p, g.Type, p.InkSubtle)
				acrylic.Chip(p, fmt.Sprintf("%d 节点", len(g.All)), p.InkSubtle)
				ui.Spacer()
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("当前 "+g.Now).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted), style.SingleLine(true))
				if acrylic.Button(p, "统一测延迟", false).Clicked() {
					a.testGroupDelay(group)
				}
				if acrylic.Button(p, "统一测速", false).Clicked() {
					a.testGroupSpeed(group)
				}
			})
			if !expanded {
				return
			}
			members := sortedMembers(a, s, group, a.proxySortIdx)
			limit := len(members)
			if limit > 60 {
				limit = 60
			}
			// TODO(mygo 1.0): .Columns(a.proxyColumns()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Columns(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Columns(style.Repeat(a.proxyColumns(), style.Fr(1))), style.Gap(8)).Children(func() {
				for _, member := range members[:limit] {
					a.proxyNodeCard(p, s, group, member, member == g.Now)
				}
			})
			if len(members) > limit {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("另有 %d 个节点未显示", len(members)-limit).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			}
		})
	}
}

func (a *App) proxyNodeCard(p acrylic.Palette, s core.Snapshot, group, member string, current bool) {
	c := ui.Current()
	info := s.Proxies[member]
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	node := ui.Column().Style(style.Width(style.Fill), style.MinHeight(104), style.Padding(t.Space(3)), style.Gap(4), style.Radius(10), style.Background(p.WashChip), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Cursor(style.CursorPointer))
	if current {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		node.Background(p.Selection).Border(1, p.Accent)
	}
	node.Children(func() {
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(member).Style(style.FontSize(a.fs(12)), style.FontWeight(style.Bold), style.SingleLine(true), style.Grow(1))
			if current {
				acrylic.Chip(p, "当前", p.Success)
			}
		})
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			typ := info.Type
			if typ == "" {
				typ = "节点"
			}
			// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(typ).Style(style.FontSize(a.fs(10)), style.TextColor(p.InkSubtle), style.SingleLine(true))
		})
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ms, ok := a.delayFor(member); ok {
				color := p.Success
				switch {
				case ms >= 500:
					color = p.Danger
				case ms >= 200:
					color = p.Warning
				}
				// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%d ms", ms).Style(style.FontSize(a.fs(12)), style.FontWeight(style.Bold), style.TextColor(color))
			} else if msg, ok := a.delayErrFor(member); ok {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(msg).Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger), style.SingleLine(true))
			} else {
				// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("未测延迟").Style(style.FontSize(a.fs(10)), style.TextColor(p.InkSubtle))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if mbps, ok := a.speedFor(member); ok {
				// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.Success) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%.1f Mbps", mbps).Style(style.FontSize(a.fs(12)), style.FontWeight(style.Bold), style.TextColor(p.Success))
			} else if msg, ok := a.speedErrFor(member); ok {
				// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(msg).Style(style.FontSize(a.fs(10)), style.TextColor(p.Danger), style.SingleLine(true))
			}
		})
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			if acrylic.Button(p, "延迟", false).Clicked() {
				a.testDelay(member)
			}
			if acrylic.Button(p, "测速", false).Clicked() {
				a.testSpeed(group, member)
			}
			ui.Spacer()
			if !current {
				if acrylic.Button(p, "切换", false).Clicked() {
					a.selectProxy(group, member)
				}
			}
		})
	})
	node.OnClick(func() {
		if current {
			a.focusProxy(group, member)
		} else {
			a.selectProxy(group, member)
		}
	})
}

func proxyGroups(s core.Snapshot) []string {
	groups := append([]string(nil), s.Groups...)
	sort.Strings(groups)
	return groups
}

func sortedMembers(a *App, s core.Snapshot, group string, by int) []string {
	if by == 0 {
		a.mu.Lock()
		if cached, ok := a.proxyNameCache[group]; ok {
			a.mu.Unlock()
			return cached
		}
		a.mu.Unlock()
	}
	members := append([]string(nil), s.Proxies[group].All...)
	switch by {
	case 1:
		sort.SliceStable(members, func(i, j int) bool {
			mi, iok := a.delayFor(members[i])
			mj, jok := a.delayFor(members[j])
			if iok != jok {
				return iok
			}
			if mi != mj {
				return mi < mj
			}
			return members[i] < members[j]
		})
	case 2:
		sort.SliceStable(members, func(i, j int) bool {
			mi, iok := a.speedFor(members[i])
			mj, jok := a.speedFor(members[j])
			if iok != jok {
				return iok
			}
			if mi != mj {
				return mi > mj
			}
			return members[i] < members[j]
		})
	default:
		sort.Strings(members)
	}
	if by == 0 {
		a.mu.Lock()
		if a.proxyNameCache == nil {
			a.proxyNameCache = map[string][]string{}
		}
		a.proxyNameCache[group] = members
		a.mu.Unlock()
	}
	return members
}

func (a *App) proxyColumns() int {
	switch a.proxyColsIdx {
	case 0:
		return 2
	case 1:
		return 3
	case 2:
		return 4
	}
	if a.win == nil {
		return 3
	}
	w, _ := a.win.ContentSize()
	// The window is never zoomed; only the text grows, so the space taken by
	// each card scales with the font factor rather than with a window zoom.
	scale := float64(a.fontFactor())
	content := float64(w) - 260*scale
	cols := int(content / (300 * scale))
	if cols < 2 {
		cols = 2
	}
	if cols > 5 {
		cols = 5
	}
	return cols
}
