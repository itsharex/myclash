package app

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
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
	{Title: "操作", Width: 150, Align: style.End},
}

// 页面自己的检索、排序与暂停是这一页的事，不塞回 App 的互斥字段：它们只影响
// 视图，留在信号里，视图绑定它们就能更新，离开再回来也还在。
var (
	connQuery    = ui.NewSignal("")
	connSort     = ui.NewSignal(0)
	connSelected = ui.NewSignal("")
	connPause    = ui.NewSignal(false)
	ruleQuery    = ui.NewSignal("")
	logQuery     = ui.NewSignal("")
	logLevel     = ui.NewSignal(0)
)

// pageHead 画页面标题：一行主标题、一行说明，颜色只取主题 token。
func pageHead(t *ui.Theme, title, sub string) {
	ui.Column().Style(style.Gap(2)).Children(func() {
		ui.Text(title).Style(style.FontSize(headPx(t, 24)), style.FontWeight(style.Bold), style.TextColor(t.Text))
		ui.Text(sub).Style(style.FontSize(bodyPx(t, 12)), style.TextColor(t.TextMuted))
	})
}

// headPx 把标题的设计像素换成当前字号：标题随字号放大得比正文慢，
// 免得字号一调，页面标题就比内容高出一倍。
func headPx(t *ui.Theme, n float32) float32 {
	return n * float32(math.Sqrt(float64(t.FontSize/11)))
}

// bodyPx 把正文的设计像素换成当前主题的字号。
func bodyPx(t *ui.Theme, n float32) float32 { return t.FontSize * n / 11 }

// errorLine 只在有错误时出现一行提示。
func errorLine(t *ui.Theme, msg func() string) {
	ui.Show(func() bool { return strings.TrimSpace(msg()) != "" }, func() {
		ui.Text(msg).Style(style.FontSize(bodyPx(t, 12)), style.TextColor(t.Danger))
	})
}

func (a *App) pageConnections() {
	t := a.theme()
	pageHead(t, "连接", "实时会话、规则与流量")

	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.SearchField(connQuery).Placeholder("搜索主机、进程、规则或链路").Style(style.Width(300))
		ui.Spacer()
		ui.Button(func() string {
			if connPause.Get() {
				return "继续"
			}
			return "暂停"
		}).OnClick(func() {
			a.toggleConnPaused()
			connPause.Set(a.connPaused)
		})
		ui.Button("关闭全部").Disabled(func() bool { return !a.us.Started.Get() }).OnClick(a.closeAllConnections)
	})
	errorLine(t, func() string { return a.us.ErrMsg.Get() })

	// 一条 memo：连接流、检索词、排序与暂停任一变化都重算一次，重绘时不再遍历。
	rows := ui.NewMemoFunc(func() []core.Connection {
		src := a.us.Connections.Get()
		if connPause.Get() {
			src = a.frozenConns
		}
		list := filterConnections(src, connQuery.Get())
		sortConnections(a, list, connSort.Get())
		return list
	}, nil)

	ui.Row().Style(style.Gap(12), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ui.Text("排序").Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Segmented(connSort, "时间", "上传", "下载", "速率")
		ui.Spacer()
		ui.Text(func() string {
			return fmt.Sprintf("连接 %d · 累计 ↑ %s / ↓ %s", len(rows.Get()), format.Bytes(a.us.ConnUp.Get()), format.Bytes(a.us.ConnDown.Get()))
		}).Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
	})
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
		ui.Text("当前没有匹配的连接。").Style(style.TextColor(t.TextMuted))
	})
	ui.Show(func() bool {
		list := rows.Get()
		if len(list) == 0 {
			return false
		}
		for _, c := range list {
			if connProcess(c) != "—" {
				return false
			}
		}
		return true
	}, func() {
		ui.Text("进程列为空：到 设置 → 高级内核 把 find-process-mode 设为 Always（会增加连接查找开销）。").
			Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
	})

	// 撑满剩余高度：表格自己滚动，窗口多高就用多高，不再留一大片空白。
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		ui.Table(rows, func(c core.Connection) string { return c.ID }, connColumns, func(c core.Connection, col int) {
			switch col {
			case 0:
				ui.Text(connHost(c)).Style(style.SingleLine(true)).Tooltip(connHost(c))
			case 1:
				ui.Text(connProcess(c)).Style(style.SingleLine(true)).Tooltip(connProcess(c))
			case 2:
				ui.Text(c.Rule).Style(style.SingleLine(true)).Tooltip(c.Rule)
			case 3:
				chain := strings.Join(c.Chains, " → ")
				ui.Text(chain).Style(style.SingleLine(true)).Tooltip(chain)
			case 4:
				ui.Text(func() string {
					// 读一次连接流：速率每秒变，跟着快照一起刷新。
					a.us.Connections.Get()
					up, down := a.connRateFor(c.ID)
					return fmt.Sprintf("↑%s ↓%s", format.Rate(int64(up)), format.Rate(int64(down)))
				}).Style(style.FontSize(bodyPx(t, 11)), style.SingleLine(true))
			case 5:
				ui.Text(format.Bytes(c.Upload)).Style(style.SingleLine(true))
			case 6:
				ui.Text(format.Bytes(c.Download)).Style(style.SingleLine(true))
			case 7:
				ui.Text(func() string {
					a.us.Connections.Get()
					return time.Since(c.Start).Round(time.Second).String()
				}).Style(style.SingleLine(true))
			case 8:
				ui.Row().Style(style.Gap(6)).Children(func() {
					ui.Button("详情").OnClick(func() {
						a.us.ConnDetailID.Set(c.ID)
						a.us.ConnDetailOpen.Set(true)
					})
					ui.Button("关闭").OnClick(func() { a.closeConnection(c.ID) })
				})
			}
		}).Select(connSelected).RowLabel(connHost).Label("连接").OnActivate(func(c core.Connection) {
			a.us.ConnDetailID.Set(c.ID)
			a.us.ConnDetailOpen.Set(true)
		}).Style(style.Grow(1), style.MinHeight(0))
	})
	a.connectionDetailModal()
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

func (a *App) pageRules() {
	t := a.theme()
	pageHead(t, "规则", "按匹配顺序列出当前生效规则")
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.SearchField(ruleQuery).Placeholder("搜索类型、内容或策略").Style(style.Width(300))
		ui.Spacer()
		ui.Button("刷新").Disabled(func() bool { return !a.us.Started.Get() }).OnClick(a.refreshRules)
	})
	errorLine(t, func() string { return a.us.ErrMsg.Get() })

	rows := ui.NewMemoFunc(func() []core.Rule {
		return filterRules(a.us.Rules.Get(), ruleQuery.Get())
	}, nil)
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
		ui.Text("没有匹配的规则。").Style(style.TextColor(t.TextMuted))
	})
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		ui.Table(rows, ruleKey, ruleColumns, func(rule core.Rule, col int) {
			switch col {
			case 0:
				ui.Textf("%d", rule.Index+1)
			case 1:
				ui.Text(rule.Type).Style(style.SingleLine(true))
			case 2:
				ui.Text(rule.Payload).Style(style.SingleLine(true)).Tooltip(rule.Payload)
			case 3:
				ui.Text(rule.Proxy).Style(style.SingleLine(true))
			case 4:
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
				ui.Button(label).OnClick(func() { a.setRuleDisabled(rule.Index, !disabled) })
			}
		}).RowLabel(func(r core.Rule) string { return r.Type + " " + r.Payload }).Label("规则")
	})
}

// ruleKey 是规则的稳定键：同一份规则表里出现序号与内容，足够唯一。
func ruleKey(r core.Rule) string {
	return fmt.Sprintf("%d\x00%s\x00%s", r.Index, r.Type, r.Payload)
}

func (a *App) pageLogs() {
	t := a.theme()
	pageHead(t, "日志", "内核实时日志")
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.SearchField(logQuery).Placeholder("过滤日志").Style(style.Width(300))
		ui.Spacer()
		ui.Button(func() string {
			if a.us.LogsPaused.Get() {
				return "继续"
			}
			return "暂停"
		}).OnClick(a.toggleLogsPaused)
		ui.Button("清空").OnClick(func() {
			a.clearLogs()
			a.frozenLogs = nil
		})
		ui.Button("复制").OnClick(func() {
			var b strings.Builder
			for _, e := range filterLogs(a.logSource(), logQuery.Get()) {
				fmt.Fprintf(&b, "%-5s %s\n", e.Type, e.Payload)
			}
			mygo.Clipboard.WriteText(b.String())
		})
	})
	errorLine(t, func() string { return a.us.ErrMsg.Get() })
	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		ui.Text("级别").Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Segmented(logLevel, "全部", "Debug", "Info", "Warning", "Error")
	})

	lines := ui.NewMemoFunc(func() []logLine {
		list := filterLogs(a.logSource(), logQuery.Get())
		if n := logLevel.Get(); n > 0 {
			levels := []string{"", "debug", "info", "warning", "error"}
			level := levels[clampIdx(n, len(levels))]
			kept := make([]core.LogEntry, 0, len(list))
			for _, e := range list {
				if strings.EqualFold(e.Type, level) {
					kept = append(kept, e)
				}
			}
			list = kept
		}
		out := make([]logLine, 0, len(list))
		for i, e := range list {
			out = append(out, logLine{n: i, e: e})
		}
		return out
	}, nil)

	ui.Show(func() bool { return len(lines.Get()) == 0 }, func() {
		ui.Text("没有匹配的日志。").Style(style.TextColor(t.TextMuted))
	})
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		ui.List(lines, func(l logLine) int { return l.n }, func(l logLine, row ui.ListRow) {
			ui.Textf("%-5s %s", l.e.Type, l.e.Payload).
				Style(style.Font("monospace"), style.FontSize(bodyPx(t, 12)), style.SingleLine(true))
		}).Label("日志")
	})
}

// logLine 是一行日志，连位置一起带走：列表的键就是位置，稳定且唯一。
type logLine struct {
	n int
	e core.LogEntry
}

// logSource 是这一页读的那份日志：暂停时读冻结的那一份。
func (a *App) logSource() []core.LogEntry {
	if a.us.LogsPaused.Get() && a.frozenLogs != nil {
		return a.frozenLogs
	}
	logs := a.us.Logs.Get()
	if len(logs) > 600 {
		logs = logs[len(logs)-600:]
	}
	return logs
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
		a.updateUI(func() { a.us.Rules.Set(rules) })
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
	if a.us.LogsPaused.Get() {
		a.us.LogsPaused.Set(false)
		a.logsPaused = false
		a.frozenLogs = nil
		a.invalidate()
		return
	}
	// 日志页只画最新的 600 条；多冻结只是留一份看不见的副本。
	frozen := append([]core.LogEntry(nil), a.us.Logs.Get()...)
	if len(frozen) > 600 {
		frozen = frozen[len(frozen)-600:]
	}
	a.frozenLogs = frozen
	a.logsPaused = true
	a.us.LogsPaused.Set(true)
	a.invalidate()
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
