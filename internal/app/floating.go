package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
	"myclash/internal/ui/icons"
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
	c := ui.Current()
	p := acrylic.For(a.dark)
	c.SetTheme(a.uiTheme(p))
	s := a.state.View()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10)).DragWindow().Children(func() {
		card := acrylic.Panel(p, 0.92).Fill().Padding(10)
		card.Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("myclash").Style(style.FontSize(a.fs(11)), style.FontWeight(style.Bold), style.TextColor(p.InkSubtle))
				ui.Spacer()
				acrylic.Chip(p, format.Rate(s.Down), p.Accent)
			})
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				acrylic.Icon(icons.ArrowDown, 14, p.Accent)
				// TODO(mygo 1.0): .FontSize(a.fs(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(format.Rate(s.Down)).Style(style.FontSize(a.fs(16)), style.FontWeight(style.Bold), style.TextColor(p.Ink))
				acrylic.Icon(icons.ArrowUp, 14, p.Success)
				// TODO(mygo 1.0): .FontSize(a.fs(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(format.Rate(s.Up)).Style(style.FontSize(a.fs(14)), style.FontWeight(style.Bold), style.TextColor(p.InkMuted))
			})
			// TODO(mygo 1.0): .FontSize(a.fs(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("连接 %d · %s", len(s.Connections), modeLabel(s.Mode)).Style(style.FontSize(a.fs(10)), style.TextColor(p.InkSubtle))
		})
	})
}
