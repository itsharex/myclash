package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/format"
	"myclash/internal/ui/widgets"
)

func (a *App) pageTraffic() {
	t := a.theme()
	pageHead(t, "流量", "按 60 秒采样的上下行历史；保留 7 天")

	// 采样一变就重算一次，折线与列表都读这一份。
	hist := ui.NewMemoFunc(func() []trafficPoint {
		a.us.History.Get()
		return a.trafficHistorySnapshot()
	}, nil)

	ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ui.Text(func() string {
			list := hist.Get()
			var up, down int64
			if len(list) > 0 {
				up, down = list[len(list)-1].TotalUp, list[len(list)-1].TotalDown
			}
			return fmt.Sprintf("本次累计 ↑ %s / ↓ %s · 采样 %d 条", format.Bytes(up), format.Bytes(down), len(list))
		}).Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Spacer()
		ui.Button("打开数据目录").OnClick(a.openDataDir)
	})
	errorLine(t, func() string { return a.us.ErrMsg.Get() })

	ui.Show(func() bool { return len(hist.Get()) < 2 }, func() {
		ui.Text("还没有足够的历史采样。内核运行后每 60 秒记录一次。").Style(style.TextColor(t.TextMuted))
	})
	ui.Show(func() bool { return len(hist.Get()) >= 2 }, func() {
		// 折线是一次画出来的，不建控件树：采样条数变了才重画这一段。
		// 采样变化就重画这张卡；Dynamic 订阅 hist，不必再拿长度当 key。
		ui.Dynamic(func() {
			rows := hist.Get()
			widgets.Card(t).Style(style.Padding(14), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Gap(10)).Children(func() {
					ui.Text("下行").Style(style.FontWeight(style.Bold), style.TextColor(t.Text))
					ui.Text("上行").Style(style.TextColor(t.TextMuted))
				})
				ui.Row().Style(style.Gap(10)).Children(func() {
					widgets.SparklineFunc(t.Accent.Alpha(0.8), len(rows), func(i int) float64 { return float64(rows[i].Down) }, 70)
					widgets.SparklineFunc(t.Success.Alpha(0.8), len(rows), func(i int) float64 { return float64(rows[i].Up) }, 70)
				})
			})
		})
	})

	samples := ui.NewMemoFunc(func() []trafficPoint {
		list := hist.Get()
		if len(list) > 240 {
			list = list[len(list)-240:]
		}
		// 最近的排在最前：日志一样的读法，最新的先看到。
		out := make([]trafficPoint, 0, len(list))
		for i := len(list) - 1; i >= 0; i-- {
			out = append(out, list[i])
		}
		return out
	}, nil)
	ui.Column().Style(style.Height(360), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		ui.List(samples, func(x trafficPoint) string { return x.Time.Format("20060102150405") }, func(x trafficPoint, row ui.ListRow) {
			ui.Textf("%s   ↑ %-10s ↓ %-10s   累计 %s / %s",
				x.Time.Format("01-02 15:04:05"), format.Rate(x.Up), format.Rate(x.Down),
				format.Bytes(x.TotalUp), format.Bytes(x.TotalDown)).
				Style(style.Font("monospace"), style.FontSize(bodyPx(t, 11)), style.SingleLine(true))
		}).Label("流量采样")
	})
}
