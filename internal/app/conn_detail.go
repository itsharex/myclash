package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
)

func (a *App) connectionDetailModal(p acrylic.Palette) {
	acrylic.Modal(p, &a.connDetailOpen, func() {
		conn := a.connDetail
		up, down := a.connRateFor(conn.ID)
		ui.Column().Style(s.Width(620), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fs(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("连接详情").Style(s.FontSize(a.fs(16)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .FontSize(a.fs(13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(connHost(conn)).Style(s.FontSize(a.fs(13)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%s → %s", sourceAddress(conn), destinationAddress(conn)).Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
			ui.Divider()
			detailRow(p, a.fontFactor(), "进程", connProcess(conn))
			if conn.Metadata.ProcessPath != "" {
				detailRow(p, a.fontFactor(), "进程路径", conn.Metadata.ProcessPath)
			}
			detailRow(p, a.fontFactor(), "网络/类型", strings.TrimSpace(conn.Metadata.Network+" "+conn.Metadata.Type))
			detailRow(p, a.fontFactor(), "规则", conn.Rule)
			detailRow(p, a.fontFactor(), "策略链", strings.Join(conn.Chains, " → "))
			detailRow(p, a.fontFactor(), "上传", format.Bytes(conn.Upload))
			detailRow(p, a.fontFactor(), "下载", format.Bytes(conn.Download))
			detailRow(p, a.fontFactor(), "实时", fmt.Sprintf("↑ %s  ↓ %s", format.Rate(int64(up)), format.Rate(int64(down))))
			detailRow(p, a.fontFactor(), "持续时间", time.Since(conn.Start).Round(time.Second).String())
			detailRow(p, a.fontFactor(), "连接 ID", conn.ID)
			ui.Row().Style(s.Gap(8)).Children(func() {
				if acrylic.Button(p, "复制详情", false).Clicked() {
					mygo.Clipboard.WriteText(connectionText(conn, up, down))
				}
				if acrylic.Button(p, "关闭连接", false).Clicked() {
					a.closeConnection(conn.ID)
					a.connDetailOpen = false
				}
				ui.Spacer()
				if acrylic.PrimaryButton(p, "关闭", false).Clicked() {
					a.connDetailOpen = false
				}
			})
		})
	})
}

func detailRow(p acrylic.Palette, scale float32, label, value string) {
	ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(scale*11), s.TextColor(p.InkSubtle), s.Width(90))
		// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(value).Style(s.FontSize(scale*11), s.TextColor(p.Ink))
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
