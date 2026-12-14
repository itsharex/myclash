package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
)

// UWP 列表与读取状态只在界面上：装成信号，视图绑定它们，后台回调在 UI 线程写。
var (
	uwpQuery  = ui.NewSignal("")
	uwpApps   = ui.NewSignalFunc([]platform.UWPApp(nil), nil)
	uwpLoaded = ui.NewSignal(false)
)

func (a *App) loadUWP() {
	if runtime.GOOS != "windows" || a.uwpBusy {
		return
	}
	a.uwpBusy = true
	a.us.UWPBusy.Set(true)
	go func() {
		apps, err := platform.ListUWP()
		a.updateUI(func() {
			a.uwpBusy = false
			a.us.UWPBusy.Set(false)
			if err != nil {
				a.setError(fmt.Errorf("读取 UWP 应用失败: %w", err))
				return
			}
			uwpApps.Set(apps)
			uwpLoaded.Set(true)
		})
	}()
}

func (a *App) pageUWP() {
	t := a.theme()
	pageHead(t, "UWP 回环", "允许 Windows 商店应用通过本机回环访问代理端口")
	if runtime.GOOS != "windows" {
		ui.Text("UWP 回环豁免仅在 Windows 可用。").Style(style.TextColor(t.TextMuted))
		return
	}
	// 第一次进这一页时读一次列表：排队到 UI 线程，不在构建视图时写信号。
	if !uwpLoaded.Peek() && !a.us.UWPBusy.Peek() {
		a.updateUI(a.loadUWP)
	}

	rows := ui.NewMemoFunc(func() []platform.UWPApp {
		q := strings.ToLower(strings.TrimSpace(uwpQuery.Get()))
		all := uwpApps.Get()
		out := make([]platform.UWPApp, 0, len(all))
		for _, app := range all {
			label := app.DisplayName
			if label == "" {
				label = app.Name
			}
			if q == "" || strings.Contains(strings.ToLower(label+" "+app.Name+" "+app.Publisher+" "+app.PackageFullName), q) {
				out = append(out, app)
			}
		}
		return out
	}, nil)

	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.SearchField(uwpQuery).Placeholder("搜索软件名、发布者或包名").Style(style.Width(320))
		ui.Spacer()
		ui.Button("刷新").Disabled(func() bool { return a.us.UWPBusy.Get() }).OnClick(func() {
			uwpLoaded.Set(false)
			a.loadUWP()
		})
	})
	ui.Text("开启后调用 CheckNetIsolation LoopbackExempt；需要管理员权限，会弹出一次 UAC。").
		Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
	errorLine(t, func() string { return a.us.ErrMsg.Get() })
	ui.Show(func() bool { return a.us.UWPBusy.Get() && !uwpLoaded.Get() }, func() {
		ui.Text("正在读取已安装的 UWP 应用…").Style(style.TextColor(t.TextMuted))
	})
	ui.Show(func() bool { return uwpLoaded.Get() && len(rows.Get()) == 0 }, func() {
		ui.Text("没有匹配的 UWP 应用。").Style(style.TextColor(t.TextMuted))
	})
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%d 个应用", len(rows.Get())) }).
			Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
		ui.Spacer()
		ui.Button("全部允许").OnClick(func() { a.setUWPLoopbackMany(rows.Get(), true) })
		ui.Button("全部移除").OnClick(func() { a.setUWPLoopbackMany(rows.Get(), false) })
	})
	ui.Column().Style(style.Height(520), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		ui.List(rows, func(app platform.UWPApp) string { return app.PackageFullName }, func(app platform.UWPApp, row ui.ListRow) {
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Gap(2), style.Grow(1)).Children(func() {
					label := app.DisplayName
					if label == "" {
						label = app.Name
					}
					ui.Text(label).Style(style.FontSize(bodyPx(t, 12)), style.FontWeight(style.Bold), style.SingleLine(true))
					if app.Publisher != "" {
						ui.Text(app.Publisher).Style(style.FontSize(bodyPx(t, 10)), style.TextColor(t.TextMuted), style.SingleLine(true))
					}
					ui.Text(app.PackageFullName).Style(style.FontSize(bodyPx(t, 9)), style.TextColor(t.TextMuted.Alpha(0.7)), style.SingleLine(true))
				})
				if app.Loopback {
					ui.Button("移除回环").OnClick(func() { a.setUWPLoopback(app, false) })
				} else {
					ui.Button("允许回环").OnClick(func() { a.setUWPLoopback(app, true) })
				}
			})
		}).Label("UWP 应用")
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
