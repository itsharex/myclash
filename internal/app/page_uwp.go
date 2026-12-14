package app

import (
	"fmt"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
	"myclash/internal/ui/acrylic"
)

func (a *App) loadUWP() {
	if runtime.GOOS != "windows" || a.uwpBusy {
		return
	}
	a.uwpBusy = true
	go func() {
		apps, err := platform.ListUWP()
		a.updateUI(func() {
			a.uwpBusy = false
			a.uwpLoaded = true
			if err != nil {
				a.setError(fmt.Errorf("读取 UWP 应用失败: %w", err))
				return
			}
			a.uwpApps = apps
		})
	}()
}

func (a *App) pageUWP(p acrylic.Palette) {
	a.header(p, "UWP 回环", "允许 Windows 商店应用通过本机回环访问代理端口")
	if runtime.GOOS != "windows" {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("UWP 回环豁免仅在 Windows 可用。").Style(s.TextColor(p.InkMuted))
		return
	}
	if !a.uwpLoaded && !a.uwpBusy {
		a.loadUWP()
	}
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		acrylic.SearchField(p, &a.uwpSearch, "搜索软件名、发布者或包名")
		ui.Spacer()
		if acrylic.Button(p, "刷新", a.uwpBusy).Clicked() {
			a.uwpLoaded = false
			a.loadUWP()
		}
	})
	// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("开启后调用 CheckNetIsolation LoopbackExempt；需要管理员权限，会弹出一次 UAC。").
		Style(s.FontSize(11), s.TextColor(p.InkSubtle))
	a.errorBar(p)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.uwpBusy && !a.uwpLoaded {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("正在读取已安装的 UWP 应用…").Style(s.TextColor(p.InkMuted))
		return
	}
	q := strings.ToLower(strings.TrimSpace(a.uwpSearch))
	var rows []platform.UWPApp
	for _, app := range a.uwpApps {
		label := app.DisplayName
		if label == "" {
			label = app.Name
		}
		if q == "" || strings.Contains(strings.ToLower(label+" "+app.Name+" "+app.Publisher+" "+app.PackageFullName), q) {
			rows = append(rows, app)
		}
	}
	if len(rows) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有匹配的 UWP 应用。").Style(s.TextColor(p.InkMuted))
		return
	}
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%d 个应用", len(rows)).Style(s.FontSize(a.fs(11)), s.TextColor(p.InkSubtle))
		ui.Spacer()
		if acrylic.Button(p, "全部允许回环", a.uwpBusy || len(rows) == 0).Clicked() {
			a.setUWPLoopbackMany(rows, true)
		}
		if acrylic.Button(p, "全部移除", a.uwpBusy || len(rows) == 0).Clicked() {
			a.setUWPLoopbackMany(rows, false)
		}
	})
	ui.Column().Style(s.Height(520), s.Background(s.Transparent), s.Radius(8), s.Padding(10), s.Overflow(s.Clip)).Children(func() {
		// TODO(mygo 1.0): ui.List takes the items and a key in 1.0, not a *ListState: ui.List(items, func(it T) K { … }, func(it T, r ui.ListRow) { … }); what ListState held are the list's methods (.Select, .SelectMany, .FollowEnd, .RowHeight…)
		ui.List(&a.uwpList, len(rows), func(i int) {
			app := rows[i]
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					label := app.DisplayName
					if label == "" {
						label = app.Name
					}
					// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.SingleLine(true))
					if app.Publisher != "" {
						// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(app.Publisher).Style(s.FontSize(a.fs(10)), s.TextColor(p.InkSubtle), s.SingleLine(true))
					}
					// TODO(mygo 1.0): .FontSize(a.fs(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(p.InkTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(app.PackageFullName).Style(s.FontSize(a.fs(9)), s.TextColor(p.InkTertiary), s.SingleLine(true))
				})
				if app.Loopback {
					if acrylic.Button(p, "移除回环", false).Clicked() {
						a.setUWPLoopback(app, false)
					}
				} else if acrylic.Button(p, "允许回环", false).Clicked() {
					a.setUWPLoopback(app, true)
				}
			})
		}).Style(s.Grow(1))
	})
}

func (a *App) setUWPLoopback(app platform.UWPApp, enable bool) {
	if a.uwpBusy {
		return
	}
	a.uwpBusy = true
	go func() {
		err := platform.SetUWPLoopback(app.PackageFullName, enable)
		a.updateUI(func() {
			a.uwpBusy = false
			if err != nil {
				a.setError(fmt.Errorf("设置 UWP 回环失败: %w", err))
				return
			}
			a.loadUWP()
		})
	}()
}

func (a *App) setUWPLoopbackMany(rows []platform.UWPApp, enable bool) {
	if a.uwpBusy {
		return
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.PackageFullName)
	}
	a.uwpBusy = true
	go func() {
		err := platform.SetUWPLoopbackMany(names, enable)
		a.updateUI(func() {
			a.uwpBusy = false
			if err != nil {
				a.setError(fmt.Errorf("批量设置 UWP 回环失败: %w", err))
				return
			}
			a.loadUWP()
		})
	}()
}
