package widgets

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card 是一张工作卡：主题表面、圆角、发丝边、一层很轻的抬升。页面里的卡片
// 都从这里来，别各自拼一套。
func Card(t *ui.Theme) ui.Element {
	return ui.Column().Style(
		s.Gap(8), s.Padding(14), s.Grow(1), s.Width(s.Fill),
		s.Background(t.Surface), s.Radius(t.Radius+4),
		s.BorderWidth(1), s.BorderColor(t.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.10)}),
	)
}

// Sparkline 画一条折线。它是笔画的，不是控件树：每个采样点不建元素。
func Sparkline(color s.Color, values []float64, height float32) ui.Element {
	return SparklineFunc(color, len(values), func(i int) float64 { return values[i] }, height)
}

// SparklineFunc 用取值函数画线，调用方不必把自己的采样类型转成 []float64。
func SparklineFunc(color s.Color, n int, valueAt func(int) float64, height float32) ui.Element {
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

// StatCard 是概览上的数字卡：标签、大数字、可选的注释与走势线。
// value 和 note 接受字符串、信号或返回字符串的函数——它们跟着状态走。
func StatCard(t *ui.Theme, label string, value func() string, note func() string, icon *ui.SVG, color s.Color, spark func() []float64) ui.Element {
	return Card(t).Style(s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(t.TextMuted))
			ui.Spacer()
			if icon != nil {
				ui.Icon(icon).Style(s.FontSize(15), s.TextColor(t.TextMuted))
			}
		})
		ui.Text(value).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(color)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		if note != nil {
			ui.Text(note).Style(s.FontSize(11), s.TextColor(t.TextMuted))
		}
		if spark != nil {
			values := spark()
			if len(values) > 1 {
				Sparkline(color.Alpha(0.8), values, 34)
			}
		}
	})
}

// SectionCard 是设置、配置这类密排页面上的分区标题。
func SectionCard(t *ui.Theme, title string) ui.Element {
	return Card(t).Style(s.Gap(10)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(t.Text))
	})
}
