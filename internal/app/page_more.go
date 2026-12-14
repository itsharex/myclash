package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
)

var connColumns = []ui.TableColumn{
	{Title: "主机", Width: 0},
	{Title: "进程", Width: 120},
	{Title: "规则", Width: 0},
	{Title: "链路", Width: 0},
	{Title: "实时 ↑/↓", Width: 130, Align: style.End},
	{Title: "上传", Width: 78, Align: style.End},
	{Title: "下载", Width: 78, Align: style.End},
	{Title: "时长", Width: 70, Align: style.End},
	{Title: "操作", Width: 116, Align: style.End},
}

func (a *App) pageConnections(p acrylic.Palette) {
	s := a.state.View()
	a.header(p, "连接", "实时会话、规则与流量")
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		acrylic.SearchField(p, &a.connSearch, "搜索主机、进程、规则或链路")
		ui.Spacer()
		label := "暂停"
		if a.connPaused {
			label = "继续"
		}
		if acrylic.Button(p, label, false).Clicked() {
			a.toggleConnPaused()
		}
		if acrylic.Button(p, "关闭全部", !s.Started).Clicked() {
			a.closeAllConnections()
		}
	})
	a.errorBar(p)

	var rows []core.Connection
	if a.connPaused {
		rows = a.cachedConnections(a.frozenConns)
	} else {
		rows = a.cachedConnections(s.Connections)
	}
	ui.Row().Style(style.Gap(12), style.Align(style.Center), style.Wrap(true)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("排序").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		acrylic.SegmentedText(p, &a.connSortIdx, "时间", "上传", "下载", "速率")
		ui.Spacer()
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("连接 %d · 累计 ↑ %s / ↓ %s", len(rows), format.Bytes(s.ConnUpload), format.Bytes(s.ConnDown)).
			Style(style.FontSize(11), style.TextColor(p.InkMuted))
	})
	if len(rows) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("当前没有匹配的连接。").Style(style.TextColor(p.InkMuted))
		return
	}
	processes := false
	for _, c := range rows {
		if connProcess(c) != "—" {
			processes = true
			break
		}
	}
	if !processes {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("进程列为空：到 设置 → 高级内核 把 find-process-mode 设为 Always（会增加连接查找开销）。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
	}
	ui.Column().Style(style.Height(520), style.Background(style.Transparent), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		// TODO(mygo 1.0): ui.Table takes the items and a key in 1.0, not a *ListState: ui.Table(items, key, columns, func(it T, col int) { … }); selection is .Select or .SelectMany
		ui.Table(&a.connState, connColumns, len(rows), func(row, col int) {
			conn := rows[row]
			switch col {
			case 0:
				ui.Text(connHost(conn)).Style(style.SingleLine(true)).Tooltip(connHost(conn))
			case 1:
				ui.Text(connProcess(conn)).Style(style.SingleLine(true)).Tooltip(connProcess(conn))
			case 2:
				ui.Text(conn.Rule).Style(style.SingleLine(true)).Tooltip(conn.Rule)
			case 3:
				ui.Text(strings.Join(conn.Chains, " → ")).Style(style.SingleLine(true)).Tooltip(strings.Join(conn.Chains, " → "))
			case 4:
				up, down := a.connRateFor(conn.ID)
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("↑%s ↓%s", format.Rate(int64(up)), format.Rate(int64(down))).Style(style.FontSize(a.fs(11)), style.SingleLine(true))
			case 5:
				ui.Text(format.Bytes(conn.Upload)).Style(style.SingleLine(true))
			case 6:
				ui.Text(format.Bytes(conn.Download)).Style(style.SingleLine(true))
			case 7:
				ui.Text(time.Since(conn.Start).Round(time.Second).String()).Style(style.SingleLine(true))
			case 8:
				if acrylic.Button(p, "详情", false).Clicked() {
					a.connDetail = conn
					a.connDetailOpen = true
				}
				if acrylic.Button(p, "关闭", false).Clicked() {
					a.closeConnection(conn.ID)
				}
			}
		}).Style(style.Grow(1))
	})
	a.connectionDetailModal(p)
}

func connProcess(c core.Connection) string {
	if c.Metadata.Process != "" {
		return c.Metadata.Process
	}
	if c.Metadata.ProcessPath != "" {
		return filepath.Base(c.Metadata.ProcessPath)
	}
	return "—"
}

func sortConnections(a *App, rows []core.Connection, by int) {
	switch by {
	case 1:
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Upload > rows[j].Upload })
	case 2:
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Download > rows[j].Download })
	case 3:
		rate := func(c core.Connection) float64 {
			up, down := a.connRateFor(c.ID)
			return up + down
		}
		sort.SliceStable(rows, func(i, j int) bool { return rate(rows[i]) > rate(rows[j]) })
	default:
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Start.After(rows[j].Start) })
	}
}

var ruleColumns = []ui.TableColumn{
	{Title: "#", Width: 52, Align: style.End},
	{Title: "类型", Width: 150},
	{Title: "内容", Width: 0},
	{Title: "策略", Width: 150},
	{Title: "命中", Width: 70, Align: style.End},
	{Title: "操作", Width: 80, Align: style.End},
}

func (a *App) pageRules(p acrylic.Palette) {
	s := a.state.View()
	a.header(p, "规则", "按匹配顺序列出当前生效规则")
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		acrylic.SearchField(p, &a.ruleSearch, "搜索类型、内容或策略")
		ui.Spacer()
		if acrylic.Button(p, "刷新", !s.Started).Clicked() {
			a.refreshRules()
		}
	})
	a.errorBar(p)

	rows := filterRules(s.Rules, a.ruleSearch)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(rows) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有匹配的规则。").Style(style.TextColor(p.InkMuted))
		return
	}
	ui.Column().Style(style.Height(520), style.Background(style.Transparent), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		// TODO(mygo 1.0): ui.Table takes the items and a key in 1.0, not a *ListState: ui.Table(items, key, columns, func(it T, col int) { … }); selection is .Select or .SelectMany
		ui.Table(&a.ruleState, ruleColumns, len(rows), func(row, col int) {
			rule := rows[row]
			switch col {
			case 0:
				ui.Textf("%d", rule.Index+1)
			case 1:
				ui.Text(rule.Type).Style(style.SingleLine(true))
			case 2:
				ui.Text(rule.Payload).Style(style.SingleLine(true))
			case 3:
				ui.Text(rule.Proxy).Style(style.SingleLine(true))
			case 4:
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if rule.Extra != nil {
					ui.Textf("%d", rule.Extra.HitCount)
				} else {
					ui.Text("—")
				}
			case 5:
				disabled := rule.Extra != nil && rule.Extra.Disabled
				label := "禁用"
				if disabled {
					label = "启用"
				}
				if acrylic.Button(p, label, false).Clicked() {
					a.setRuleDisabled(rule.Index, !disabled)
				}
			}
		}).Style(style.Grow(1))
	})
}

func (a *App) pageLogs(p acrylic.Palette) {
	// The list below caps at 600 rows; copying more is wasted work on every
	// repaint (and a second copy of the same log data while paused).
	logs := a.state.RecentLogs(600)
	if a.logsPaused {
		logs = a.frozenLogs
	}
	a.header(p, "日志", "内核实时日志")
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		acrylic.SearchField(p, &a.logSearch, "过滤日志")
		ui.Spacer()
		pause := "暂停"
		if a.logsPaused {
			pause = "继续"
		}
		if acrylic.Button(p, pause, false).Clicked() {
			a.toggleLogsPaused()
		}
		if acrylic.Button(p, "清空", false).Clicked() {
			a.clearLogs()
			a.frozenLogs = nil
		}
		if acrylic.Button(p, "复制", false).Clicked() {
			var b strings.Builder
			for _, e := range filterLogs(logs, a.logSearch) {
				fmt.Fprintf(&b, "%-5s %s\n", e.Type, e.Payload)
			}
			mygo.Clipboard.WriteText(b.String())
		}
	})
	a.errorBar(p)
	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("级别").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		acrylic.SegmentedText(p, &a.logLevelFilter, "全部", "Debug", "Info", "Warning", "Error")
	})

	rows := filterLogs(logs, a.logSearch)
	if a.logLevelFilter > 0 {
		levels := []string{"", "debug", "info", "warning", "error"}
		level := levels[clampIdx(a.logLevelFilter, len(levels))]
		kept := rows[:0]
		for _, e := range rows {
			if strings.EqualFold(e.Type, level) {
				kept = append(kept, e)
			}
		}
		rows = kept
	}
	if len(rows) > 600 {
		rows = rows[len(rows)-600:]
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(rows) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("暂无日志。").Style(style.TextColor(p.InkMuted))
		return
	}
	a.logState.FollowEnd = !a.logsPaused
	// TODO(mygo 1.0): .Background(p.Code) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Height(520), style.Background(p.Code), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		// TODO(mygo 1.0): ui.List takes the items and a key in 1.0, not a *ListState: ui.List(items, func(it T) K { … }, func(it T, r ui.ListRow) { … }); what ListState held are the list's methods (.Select, .SelectMany, .FollowEnd, .RowHeight…)
		ui.List(&a.logState, len(rows), func(i int) {
			e := rows[i]
			// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%-5s %s", e.Type, e.Payload).Style(style.Font("monospace"), style.FontSize(a.fs(12)), style.SingleLine(true))
		}).Style(style.Grow(1))
	})
}

func (a *App) refreshRules() {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	go func() {
		rules, err := client.Rules(a.ctx)
		if err != nil {
			a.setError(err)
			return
		}
		a.updateUI(func() { a.state.SetRules(rules) })
	}()
}

func (a *App) closeAllConnections() {
	a.mu.Lock()
	client := a.client
	a.mu.Unlock()
	if client == nil {
		return
	}
	go func() {
		if err := client.CloseAllConnections(a.ctx); err != nil {
			a.setError(err)
		}
	}()
}

func (a *App) toggleLogsPaused() {
	if a.logsPaused {
		a.logsPaused = false
		a.frozenLogs = nil
		return
	}
	// The log page only draws the newest 600 entries; freezing more only
	// keeps a second copy of data the user cannot see.
	a.frozenLogs = a.state.RecentLogs(600)
	a.logsPaused = true
}

// filterConnections returns a slice the caller owns.
//
// The empty query used to return the input slice directly, and sortConnections
// then sorted it in place. The input comes from State.View(), which documents
// its slices as read-only and shares them with the connections stream, so every
// rendered frame rewrote the snapshot the background goroutine was publishing.
func filterConnections(in []core.Connection, q string) []core.Connection {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return append([]core.Connection(nil), in...)
	}
	out := make([]core.Connection, 0, len(in))
	for _, c := range in {
		hay := strings.ToLower(c.Metadata.Host + " " + c.Metadata.Process + " " + c.Metadata.ProcessPath + " " + c.Metadata.SourceIP + " " + c.Metadata.DestinationIP + " " + c.Rule + " " + strings.Join(c.Chains, " "))
		if strings.Contains(hay, q) {
			out = append(out, c)
		}
	}
	return out
}

func filterRules(in []core.Rule, q string) []core.Rule {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return append([]core.Rule(nil), in...)
	}
	out := make([]core.Rule, 0, len(in))
	for _, r := range in {
		hay := strings.ToLower(r.Type + " " + r.Payload + " " + r.Proxy)
		if strings.Contains(hay, q) {
			out = append(out, r)
		}
	}
	return out
}

func filterLogs(in []core.LogEntry, q string) []core.LogEntry {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return in
	}
	out := make([]core.LogEntry, 0, len(in))
	for _, e := range in {
		if strings.Contains(strings.ToLower(e.Payload), q) || strings.Contains(strings.ToLower(e.Type), q) {
			out = append(out, e)
		}
	}
	return out
}

func connHost(c core.Connection) string {
	if c.Metadata.Host != "" {
		return c.Metadata.Host
	}
	if c.Metadata.DestinationIP != "" {
		return c.Metadata.DestinationIP
	}
	return c.Metadata.ProcessPath
}
