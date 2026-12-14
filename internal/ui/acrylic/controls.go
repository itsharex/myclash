package acrylic

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// —— 洗色阶梯 ——
)

// Kind 是控件静息时站在梯子的哪一级。
type Kind uint8

const (
	// Ghost 静息透明：工具按钮、× 键、列表行、分段格、标签芯片。
	Ghost Kind = iota
	// Filled 静息 WashChip：次级按钮、选择器、输入框、分段轨道、勾选框。
	Filled
)

// Wash 是控件这一帧的底色。状态只在一条梯子上往上走，不换几何：
//
//	          静息        悬停           按下 / 选中 / 进行中
//	Ghost     透明        WashHover      WashSelected
//	Filled    WashChip    WashSelected   WashSelected
func (p Palette) Wash(k Kind, hovered, active bool) style.Color {
	switch {
	case active, hovered && k == Filled:
		return p.WashSelected
	case hovered:
		return p.WashHover
	case k == Filled:
		return p.WashChip
	}
	return style.Transparent
}

// Edge 是实心控件的边：静息 Hairline，悬停 / 按下 HairlineStrong。边框一直
// 占着 1px、只换颜色 —— 状态变化时加减边框会让布局抖一下。
func (p Palette) Edge(hovered, active bool) style.Color {
	if hovered || active {
		return p.HairlineStrong
	}
	return p.Hairline
}

// —— 图标 ——

// Icon 画一颗 size×size 的单色图标。
func Icon(svg *ui.SVG, size float32, color style.Color) ui.Element {
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Icon(svg, r, color)
	})
}

// —— 按钮 ——
//
// 四颗按钮都把 Label / Tooltip 写在 Disabled 前面：框架的 Tooltip 在构建时问
// 一次 Hovered()，而禁用元素不报悬停 —— 顺序反过来，「为什么点不了」那句
// 提示就永远浮不出来。返回元素，调用方问 Clicked()。

// IconButton 是 28×28 的幽灵图标键（工具栏上的刷新、设置）。
func IconButton(p Palette, label string, icon *ui.SVG, disabled bool) ui.Element {
	btn := ui.ButtonBase().Style(style.Width(28), style.Height(28), style.NoShrink(true), style.Radius(RadiusSM), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Label(label).Tooltip(label).Disabled(disabled)
	fg := p.InkSubtle
	if disabled {
		fg = p.InkTertiary
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		btn.Cursor(style.CursorDefault)
	} else {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		hov, act := btn.Hovered(), btn.Pressed()
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Background(p.Wash(Ghost, hov, act))
		if hov || act {
			fg = p.Ink
		}
	}
	Fade(btn)
	btn.Children(func() { Icon(icon, 15, fg) })
	return btn
}

// ToolButton 是图标 + 文字的幽灵键（工具栏上的「抓取」「推送」）。
func ToolButton(p Palette, label string, icon *ui.SVG, disabled bool) ui.Element {
	btn := ui.ButtonBase().Style(style.Height(28), style.NoShrink(true), style.Radius(RadiusSM), style.Padding(0, 9), style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label(label).Tooltip(label).Disabled(disabled)
	fg := p.InkSubtle
	if disabled {
		fg = p.InkTertiary
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		btn.Cursor(style.CursorDefault)
	} else {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		hov, act := btn.Hovered(), btn.Pressed()
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Background(p.Wash(Ghost, hov, act))
		if hov || act {
			fg = p.Ink
		}
	}
	Fade(btn)
	btn.Children(func() {
		if icon != nil {
			Icon(icon, 15, fg)
		}
		// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(T(TextButton)), style.FontWeight(style.Weight(WeightMedium)), style.SingleLine(true), style.TextColor(fg))
	})
	return btn
}

// Button 是次级按钮：WashChip 底 + 发丝边 + InkMuted 字。「取消」「关闭」
// 「重试」都是它；主次靠「有没有实心底」分，不靠色相。
func Button(p Palette, label string, disabled bool) ui.Element {
	btn := ui.ButtonBase().Style(style.NoShrink(true), style.Height(28), style.Radius(RadiusMD), style.Padding(0, 12), style.Gap(5), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label(label).Tooltip(label).Disabled(disabled)
	bg, edge, fg := style.Transparent, p.Hairline, p.InkTertiary
	if !disabled {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		hov, act := btn.Hovered(), btn.Pressed()
		bg, edge, fg = p.Wash(Filled, hov, act), p.Edge(hov, act), p.InkMuted
		if hov || act {
			fg = p.Ink
		}
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	btn.Background(bg).Border(1, edge)
	Fade(btn)
	btn.Children(func() {
		// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(T(TextButton)), style.FontWeight(style.Weight(WeightMedium)), style.TextColor(fg))
	})
	return btn
}

// PrimaryButton 是主按钮：实心强调色。一屏 / 一个对话框至多一颗 —— 并排两颗
// 蓝按钮，用户就得先读字才知道哪颗是要走的那一步。禁用时退成 WashChip。
func PrimaryButton(p Palette, label string, disabled bool) ui.Element {
	btn := ui.ButtonBase().Style(style.NoShrink(true), style.Height(28), style.Radius(RadiusMD), style.Padding(0, 12), style.Gap(5), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label(label).Tooltip(label).Disabled(disabled)
	bg, edge, fg := p.Accent, p.Accent, p.AccentText
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case disabled:
		bg, edge, fg = p.WashChip, p.Hairline, p.InkTertiary
	case btn.Pressed():
		bg, edge = p.AccentPressed, p.AccentPressed
	case btn.Hovered():
		bg, edge = p.AccentHover, p.AccentHover
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	btn.Background(bg).Border(1, edge)
	Fade(btn)
	btn.Children(func() {
		// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(T(TextButton)), style.FontWeight(style.Weight(WeightMedium)), style.TextColor(fg))
	})
	return btn
}

// —— 芯片 ——

// Chip 是芯片 / 徽章：WashChip 底 + 发丝边 + InkMuted 字。语义只靠那颗 6px
// 圆点（dot 传 ui.Transparent 就不画）—— 一行四枚整块涂色的药丸，读的人
// 只看见色块，认不出字。
func Chip(p Palette, label string, dot style.Color) ui.Element {
	// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	chip := ui.Row().Style(style.Height(18), style.NoShrink(true), style.Align(style.Center), style.Gap(4), style.Padding(0, 6), style.Radius(RadiusXS), style.Background(p.WashChip), style.BorderWidth(1), style.BorderColor(p.Hairline)).Label(label)
	chip.Children(func() {
		if dot.A > 0 {
			ui.Box().Style(style.Width(6), style.Height(6), style.NoShrink(true), style.Radius(3), style.Background(dot))
		}
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(T(TextCaption)), style.FontWeight(style.Weight(WeightMedium)), style.SingleLine(true), style.TextColor(p.InkMuted))
	})
	return chip
}

// Kbd 是快捷键提示（⌘K）：WashKbd 底，字取最淡的一档。
func Kbd(p Palette, keys string) ui.Element {
	// TODO(mygo 1.0): .Background(p.WashKbd) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.NoShrink(true), style.Radius(RadiusXS), style.Padding(1, 5), style.Background(p.WashKbd)).Children(func() {
		// TODO(mygo 1.0): .TextColor(p.InkTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(keys).Style(style.FontSize(T(TextCaption)), style.TextColor(p.InkTertiary))
	})
}

// —— 输入 ——

// SearchField 是筛选框：WashChip 底、放大镜、无脸的输入框，返回里面那个输入
// 元素（问 Focused / Changed 用它）。不用 ui.SearchField：带脸的输入框会在
// 洗色上再叠一层自己的不透明底，placeholder 也写死成英文。
//
// 边框一直占 1px、只换颜色：静息 HairlineStrong（输入框要比分割线重一档才立
// 得起来），悬停 HairlineTertiary，聚焦 Accent。
func SearchField(p Palette, value *string, placeholder string) ui.Element {
	var in ui.Element
	// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Row().Style(style.Height(28), style.NoShrink(true), style.Align(style.Center), style.Gap(6), style.Padding(0, 8), style.Radius(RadiusMD), style.Background(p.WashChip)).
		Label(placeholder).Children(func() {
		Icon(IconSearch, 12, p.InkSubtle)
		in = ui.TextInputBase(value).
			Placeholder(placeholder).Style(style.Grow(1), style.MinWidth(0)).
			Label(placeholder)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if value != nil && *value != "" {
			clear := ui.ButtonBase().Style(style.Width(16), style.Height(16), style.Radius(RadiusPill), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Label("Clear")
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if clear.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				clear.Background(p.WashSelected)
			}
			Fade(clear)
			clear.Children(func() { Icon(IconX, 10, p.InkSubtle) })
			// TODO(mygo 1.0): this handler changes *value, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			clear.OnClick(func() {
				*value = ""
			})
		}
	})
	edge := p.HairlineStrong
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case in.Valid() && in.Focused():
		edge = p.Accent
	case box.Hovered():
		edge = p.HairlineTertiary
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	box.Border(1, edge)
	return in
}

// Checkbox 是落在亚克力层上的勾选框。不用 ui.Checkbox：框架那颗未勾选时
// 铺 t.Background —— 和卡片同色、却是不透明的，卡片一透就是一颗实心方块。
// 点击、Space、无障碍角色都还是 CheckboxBase 的，尺寸照框架那颗取。
func Checkbox(p Palette, checked *bool, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.CheckboxBase(checked).Style(style.Gap(t.Space(2)), style.Align(style.Center)).
		FocusRing(false).Label(label)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	on, hovered := *checked, row.Hovered()
	row.Children(func() {
		// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(RadiusXS), style.NoShrink(true))
		switch {
		case on:
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			box.Background(p.Accent).Border(1, p.Accent)
		case hovered:
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			box.Background(p.WashSelected).Border(1, p.HairlineTertiary)
		default:
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			box.Background(p.WashChip).Border(1, p.HairlineStrong)
		}
		Fade(box)
		box.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if on {
				pt.Icon(IconCheck, ui.Rect{X: r.X + 3, Y: r.Y + 3, W: r.W - 6, H: r.H - 6}, p.AccentText)
			}
			if row.FocusVisible() {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{RadiusXS, RadiusXS, RadiusXS, RadiusXS})
				pt.FocusRing(r, [4]float32{RadiusXS, RadiusXS, RadiusXS, RadiusXS})
			}
		})
		if label != "" {
			// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.TextColor(p.Ink))
		}
	})
	return row
}

// —— 分段控件 ——

// SegmentedText 是文字分段控件：轨道 WashChip + 发丝边，格子是 Ghost 梯子，
// 选中的格子再描一道 HairlineStrong。每一格的边框一直占着 1px（未选中是透明
// 的），选中只换颜色 —— 加边框会把这一格撑宽 2px，右边的格子跟着挪。
//
// 轨道圆角 MD、格子 SM：格子四周缩 2px，8 − 2 = 6 正好同心。
func SegmentedText(p Palette, selected *int, labels ...string) ui.Element {
	parts := ui.SegmentedBase(selected)
	g := parts.Group
	g.Height(28).AlignItems(style.Center).Padding(2).Gap(2).Radius(RadiusMD).
		Background(p.WashChip).Border(1, p.Hairline)
	g.Children(func() {
		for i, label := range labels {
			// TODO(mygo 1.0): .Segment() takes no index in 1.0: the first call makes segment 0, the next segment 1, so call it in their order (it was i)
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			s := parts.Segment().Height(22).Padding(0, 10).Radius(RadiusSM).
				Cursor(style.CursorPointer).Label(label)
			segment(p, s, i == *selected, func(fg style.Color) {
				ui.Text(label).Style(style.FontSize(T(TextBodySM)), style.FontWeight(style.Weight(WeightMedium)), style.SingleLine(true), style.TextColor(fg))
			})
		}
	})
	// 框架的分段控件在 Changed 里应用这一帧的输入；不问的话调用方读到的
	// *selected 还是上一帧的。
	g.Changed()
	return g
}

// Segment 是图标分段控件的一格。
type Segment struct {
	Label string // 无障碍名字、悬停提示
	Icon  *ui.SVG
}

// SegmentedIcons 是图标分段控件（视图切换）。轨道不铺底、不描边：工具栏已经
// 坐在卡片上，再套一圈框就是「框里的框」。
func SegmentedIcons(p Palette, selected *int, items ...Segment) ui.Element {
	parts := ui.SegmentedBase(selected)
	g := parts.Group
	g.Height(28).AlignItems(style.Center).Padding(2).Gap(2)
	g.Children(func() {
		for i, it := range items {
			// TODO(mygo 1.0): .Segment() takes no index in 1.0: the first call makes segment 0, the next segment 1, so call it in their order (it was i)
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Center is an attribute now: put s.Align(s.Center), s.Justify(s.Center) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
			s := parts.Segment().Size(26, 24).Radius(RadiusSM).Center().
				Cursor(style.CursorPointer).Label(it.Label).Tooltip(it.Label)
			segment(p, s, i == *selected, func(fg style.Color) { Icon(it.Icon, 14, fg) })
		}
	})
	g.Changed()
	return g
}

func segment(p Palette, s ui.Element, sel bool, content func(fg style.Color)) {
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hov := s.Hovered()
	fg, edge := p.InkMuted, style.Transparent
	if sel {
		fg, edge = p.Ink, p.HairlineStrong
	} else if hov {
		fg = p.Ink
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	s.Background(p.Wash(Ghost, hov, sel)).Border(1, edge)
	Fade(s)
	s.Children(func() { content(fg) })
}

// —— 列表与条带 ——

// Row 是列表 / 树里的一行：静息不铺底，悬停 WashHover，选中 Selection（强调
// 淡染的底带）。返回的行上接着 Children、问 Clicked。
func Row(p Palette, selected bool) ui.Element {
	row := ui.Row().Style(style.Height(28), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 8), style.Gap(8), style.Align(style.Center), style.Radius(RadiusSM), style.Cursor(style.CursorPointer))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case selected:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(p.Selection)
	case row.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(p.WashHover)
	}
	Fade(row)
	return row
}

// HeaderStrip 是卡片里抬一档的栏头（文件名、状态、整文件操作）：WashChip 底，
// 下沿一道发丝线。
func HeaderStrip(p Palette) ui.Element {
	// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(style.Height(34), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 12), style.Gap(8), style.Align(style.Center), style.Background(p.WashChip), style.BorderColor(p.Hairline), style.BorderWidth(0, 0, 1, 0))
}

// FooterStrip 是常驻的状态栏（总计、计数）：WashChip 底，上沿一道发丝线 ——
// 不画出来，这几个字就浮在底上，像谁忘了删的一行。
func FooterStrip(p Palette) ui.Element {
	// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(style.NoShrink(true), style.Width(style.Fill), style.Padding(7, 12), style.Gap(6), style.Align(style.Center), style.Background(p.WashChip), style.BorderColor(p.Hairline), style.BorderWidth(1, 0, 0, 0))
}

// SplitterGrip 是分隔条的命中宽度：一条发丝线是世界上最难点中的东西。
const SplitterGrip = 6

// Splitter 是两栏之间能拖的缝。屏上只有 1px 发丝线（悬停 / 按下提亮到
// HairlineStrong，不用强调色：它是边界，不是主操作），命中区两侧各探出
// (SplitterGrip−1)/2。不用 ui.Split：它拿 t.Border 画线，而 Theme 把 Border
// 设成了透明 —— 照搬的话这条缝在屏上一根线都没有。
//
// vertical 为真时线是竖的，size 是左栏宽度；否则线是横的，size 是上栏高度。
// 拖动夹在 [lo, hi]，双击回到 reset。把它摆在两栏之间（占 1px）。
func Splitter(p Palette, size *float32, lo, hi, reset float32, vertical bool) ui.Element {
	const off = (SplitterGrip - 1) / 2.0
	slot := ui.Box().Style(style.NoShrink(true))
	if vertical {
		// TODO(mygo 1.0): .FillHeight is an attribute now: put s.Height(s.Fill) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		slot.Width(1).FillHeight()
	} else {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		slot.Height(1).FillWidth()
	}
	slot.Children(func() {
		h := ui.Box().Style(style.Position(style.Absolute)).Role(ui.RoleNone)
		if vertical {
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			h.Top(0).Bottom(0).Left(-off).Width(SplitterGrip).Cursor(style.CursorResizeEW)
		} else {
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			h.Left(0).Right(0).Top(-off).Height(SplitterGrip).Cursor(style.CursorResizeNS)
		}
		// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
		if h.DoubleClicked() {
			*size = reset
		}
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if dx, dy, held := h.Dragged(); held {
			d := dy
			if vertical {
				d = dx
			}
			*size = min(max(*size+d, lo), hi)
		}
		h.Draw(func(pt *ui.Painter, r ui.Rect) {
			line := p.Hairline
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if h.Hovered() || h.Pressed() {
				line = p.HairlineStrong
			}
			if vertical {
				pt.Fill(ui.Rect{X: r.X + off, Y: r.Y, W: 1, H: r.H}, line, 0)
			} else {
				pt.Fill(ui.Rect{X: r.X, Y: r.Y + off, W: r.W, H: 1}, line, 0)
			}
		})
	})
	return slot
}
