package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/format"
	"myclash/internal/ui/widgets"
)

func (a *App) setupFloating() {
	if a.floating != nil {
		return
	}
	opts := mygo.WindowOptions{
		Title:           "myclash 悬浮窗",
		StateKey:        "floating",
		Width:           220,
		Height:          84,
		Frameless:       true,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		DisableResize:   true,
		Transparent:     true,
		BackgroundColor: "#00000000",
		Content:         ui.View(a.floatView),
	}
	a.floating = mygo.NewWindow(opts)
	a.floating.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		a.floating.Hide()
	})
}

func (a *App) toggleFloating() {
	a.setupFloating()
	if a.floating == nil {
		return
	}
	if a.floating.IsVisible() {
		a.floating.Hide()
	} else {
		a.floating.Show()
		// TODO(mygo 1.0): w.Invalidate() only repaints in 1.0, and runs no view again: keep what the view shows in signals, and set them (from a goroutine, in c.Post or w.Update)
		a.floating.Invalidate()
	}
}

func (a *App) floatView() {
	t := a.theme()
	ui.Current().SetTheme(t)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10)).DragWindow().Children(func() {
		widgets.Card(t).Style(style.Padding(10), style.Gap(6)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Text("myclash").Style(style.FontSize(bodyPx(t, 11)), style.FontWeight(style.Bold), style.TextColor(t.TextMuted))
				ui.Spacer()
				ui.Badge(func() string { return format.Rate(a.us.Down.Get()) })
			})
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("↓").Style(style.FontSize(bodyPx(t, 13)), style.TextColor(t.Accent))
				ui.Text(func() string { return format.Rate(a.us.Down.Get()) }).
					Style(style.FontSize(bodyPx(t, 16)), style.FontWeight(style.Bold), style.TextColor(t.Text))
				ui.Text("↑").Style(style.FontSize(bodyPx(t, 13)), style.TextColor(t.Success))
				ui.Text(func() string { return format.Rate(a.us.Up.Get()) }).
					Style(style.FontSize(bodyPx(t, 12)), style.TextColor(t.TextMuted))
			})
		})
	})
}
