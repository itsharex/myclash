package app

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
	"myclash/internal/ui/widgets"
)

func (a *App) pageTraffic(p acrylic.Palette) {
	a.header(p, "流量", "按 60 秒采样的上下行历史；保留 7 天")
	hist := a.trafficHistorySnapshot()
	ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
		s := a.state.View()
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("本次累计 ↑ %s / ↓ %s", format.Bytes(s.TotalUp), format.Bytes(s.TotalDown)).
			Style(style.FontSize(11), style.TextColor(p.InkMuted))
		ui.Spacer()
		if acrylic.Button(p, "打开数据目录", false).Clicked() {
			a.openDataDir()
		}
	})
	a.errorBar(p)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(hist) < 2 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("还没有足够的历史采样。内核运行后每 60 秒记录一次。").Style(style.TextColor(p.InkMuted))
		return
	}
	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()))
	panel.Children(func() {
		ui.Row().Style(style.Gap(10)).Children(func() {
			ui.Text("下行").Style(style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("上行").Style(style.TextColor(p.InkSubtle))
		})
		ui.Row().Style(style.Gap(10)).Children(func() {
			widgets.SparklineFunc(p.Accent.Alpha(0.8), len(hist), func(i int) float64 { return float64(hist[i].Down) }, 70)
			widgets.SparklineFunc(p.Success.Alpha(0.8), len(hist), func(i int) float64 { return float64(hist[i].Up) }, 70)
		})
	})
	rows := hist
	if len(rows) > 240 {
		rows = rows[len(rows)-240:]
	}
	ui.Column().Style(style.Height(360), style.Background(style.Transparent), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		// TODO(mygo 1.0): ui.List takes the items and a key in 1.0, not a *ListState: ui.List(items, func(it T) K { … }, func(it T, r ui.ListRow) { … }); what ListState held are the list's methods (.Select, .SelectMany, .FollowEnd, .RowHeight…)
		ui.List(&a.trafficState, len(rows), func(i int) {
			x := rows[len(rows)-1-i]
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%s   ↑ %-10s ↓ %-10s   累计 %s / %s",
				x.Time.Format("01-02 15:04:05"), format.Rate(x.Up), format.Rate(x.Down),
				format.Bytes(x.TotalUp), format.Bytes(x.TotalDown)).
				Style(style.Font("monospace"), style.FontSize(a.fs(11)), style.SingleLine(true))
		}).Style(style.Grow(1))
	})
}
