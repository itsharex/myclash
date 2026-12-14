package widgets

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/ui/acrylic"
)

// Sparkline draws a live line for a bounded series. It is painted, not a
// widget tree: no allocation per point and no child per sample.
func Sparkline(color s.Color, values []float64, height float32) ui.Element {
	return SparklineFunc(color, len(values), func(i int) float64 { return values[i] }, height)
}

// SparklineFunc draws a line from a value accessor. Callers with their own
// sample structs avoid converting a slice to []float64 on every frame.
func SparklineFunc(color s.Color, n int, valueAt func(int) float64, height float32) ui.Element {
	// Scratch buffers live with this element: StrokePolyline copies what it
	// needs before returning, so reusing them each frame avoids allocating a
	// fresh point slice (up to ~80KB on the traffic page) on every repaint.
	var values []float64
	var pts [][2]float32
	return ui.Box().Style(s.Width(s.Fill), s.Height(height)).Draw(func(p *ui.Painter, r ui.Rect) {
		if n < 2 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, color.Alpha(0.25), 0)
			return
		}
		if cap(values) < n {
			values = make([]float64, n)
			pts = make([][2]float32, n)
		} else {
			values = values[:n]
			pts = pts[:n]
		}
		maxV := 0.0
		for i := 0; i < n; i++ {
			v := valueAt(i)
			values[i] = v
			if v > maxV {
				maxV = v
			}
		}
		if maxV <= 0 {
			maxV = 1
		}
		for i := 0; i < n; i++ {
			x := r.X + r.W*float32(i)/float32(n-1)
			y := r.Y + r.H - float32(values[i]/maxV)*r.H
			pts[i] = [2]float32{x, y}
		}
		p.StrokePolyline(pts, 1.5, color)
	})
}

// StatCard is the overview's numbered tile: a label, a big value, an optional
// note and sparkline, all on one work card.
func StatCard(p acrylic.Palette, opacity float64, label, value, note string, icon *ui.SVG, color s.Color, graph []float64) ui.Element {
	card := acrylic.Card(p, opacity).Padding(14).Grow(1)
	card.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(12), s.TextColor(p.InkSubtle))
			ui.Spacer()
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if icon != nil {
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(icon).Style(s.FontSize(15), s.TextColor(p.InkSubtle))
			}
		})
		ui.Text(value).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(color)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		if note != "" {
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(note).Style(s.FontSize(11), s.TextColor(p.InkMuted))
		}
		if len(graph) > 1 {
			Sparkline(color.Alpha(0.8), graph, 34)
		}
	})
	return card
}

// StatCardFunc is StatCard with a value accessor for the sparkline, so the
// caller need not build a []float64 from its own sample type each frame.
func StatCardFunc(p acrylic.Palette, opacity float64, label, value, note string, icon *ui.SVG, color s.Color, n int, valueAt func(int) float64) ui.Element {
	card := acrylic.Card(p, opacity).Padding(14).Grow(1)
	card.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(12), s.TextColor(p.InkSubtle))
			ui.Spacer()
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if icon != nil {
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(icon).Style(s.FontSize(15), s.TextColor(p.InkSubtle))
			}
		})
		ui.Text(value).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(color)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		if note != "" {
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(note).Style(s.FontSize(11), s.TextColor(p.InkMuted))
		}
		if n > 1 {
			SparklineFunc(color.Alpha(0.8), n, valueAt, 34)
		}
	})
	return card
}

// SectionCard is a titled block for dense pages (settings, profiles).
func SectionCard(p acrylic.Palette, opacity float64, title string) ui.Element {
	card := acrylic.Card(p, opacity).Padding(14).Grow(1)
	card.Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold))
	})
	return card
}
