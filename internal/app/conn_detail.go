package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
	"myclash/internal/ui/format"
)

func (a *App) connectionDetailModal() {
	t := a.theme()
	ui.DialogBase(a.us.ConnDetailOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.35)))
		panel.Style(
			style.Width(620), style.Padding(18), style.Gap(6),
			style.Background(t.Background), style.Radius(t.Radius+4),
			style.BorderWidth(1), style.BorderColor(t.Border),
		)
		conn, ok := a.connectionByID(a.us.ConnDetailID.Peek())
		if !ok {
			ui.Text("这条连接已经结束。").Style(style.TextColor(t.TextMuted))
			return
		}
		up, down := a.connRateFor(conn.ID)
		ui.Text("连接详情").Style(style.FontSize(bodyPx(t, 16)), style.FontWeight(style.Bold), style.TextColor(t.Text))
		ui.Text(connHost(conn)).Style(style.FontSize(bodyPx(t, 13)), style.FontWeight(style.Bold), style.TextColor(t.Text))
		ui.Textf("%s → %s", sourceAddress(conn), destinationAddress(conn)).
			Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Divider()
		detailRow(t, "进程", connProcess(conn))
		if conn.Metadata.ProcessPath != "" {
			detailRow(t, "进程路径", conn.Metadata.ProcessPath)
		}
		detailRow(t, "网络/类型", strings.TrimSpace(conn.Metadata.Network+" "+conn.Metadata.Type))
		detailRow(t, "规则", conn.Rule)
		detailRow(t, "策略链", strings.Join(conn.Chains, " → "))
		detailRow(t, "上传", format.Bytes(conn.Upload))
		detailRow(t, "下载", format.Bytes(conn.Download))
		detailRow(t, "实时", fmt.Sprintf("↑ %s  ↓ %s", format.Rate(int64(up)), format.Rate(int64(down))))
		detailRow(t, "持续时间", time.Since(conn.Start).Round(time.Second).String())
		detailRow(t, "连接 ID", conn.ID)
		ui.Row().Style(style.Gap(8)).Children(func() {
			ui.Button("复制详情").OnClick(func() { mygo.Clipboard.WriteText(connectionText(conn, up, down)) })
			ui.Button("关闭连接").OnClick(func() {
				a.closeConnection(conn.ID)
				a.us.ConnDetailOpen.Set(false)
			})
			ui.Button("关闭").OnClick(func() { a.us.ConnDetailOpen.Set(false) })
		})
	})
}

// connectionByID 在当前的连接快照里找这条连接：详情跟着连接流走，连接结束时
// 面板说它结束了，而不是拿一份过时的副本继续显示。
func (a *App) connectionByID(id string) (core.Connection, bool) {
	for _, c := range a.us.Connections.Peek() {
		if c.ID == id {
			return c, true
		}
	}
	return core.Connection{}, false
}

func detailRow(t *ui.Theme, label, value string) {
	ui.Row().Style(style.Gap(10), style.Align(style.Start)).Children(func() {
		ui.Text(label).Style(style.Width(96), style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Text(value).Style(style.FontSize(bodyPx(t, 12)), style.TextColor(t.Text), style.Grow(1))
	})
}

func sourceAddress(c core.Connection) string {
	if c.Metadata.SourceIP == "" {
		return "—"
	}
	return c.Metadata.SourceIP + ":" + c.Metadata.SourcePort
}

func destinationAddress(c core.Connection) string {
	if c.Metadata.DestinationIP == "" {
		return "—"
	}
	return c.Metadata.DestinationIP + ":" + c.Metadata.DestinationPort
}

func connectionText(c core.Connection, upRate, downRate float64) string {
	return fmt.Sprintf("host: %s\nprocess: %s\npath: %s\nrule: %s\nchains: %s\nupload: %s\ndownload: %s\nrate: ↑%s ↓%s\nid: %s",
		connHost(c), connProcess(c), c.Metadata.ProcessPath, c.Rule,
		strings.Join(c.Chains, " → "), format.Bytes(c.Upload), format.Bytes(c.Download),
		format.Rate(int64(upRate)), format.Rate(int64(downRate)), c.ID)
}
