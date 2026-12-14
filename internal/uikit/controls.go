package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Kind 是控件静息时站在洗色梯子的哪一级。
type Kind uint8

const (
	// Ghost 静息透明：工具按钮、× 键、列表行、分段格、标签芯片。
	Ghost Kind = iota
	// Filled 静息 WashChip：次级按钮、选择器、输入框、分段轨道、勾选框。
	Filled
)

// Wash 是控件静息时的底色。状态只在一条梯子上往上走，不换几何。
func (p Palette) Wash(k Kind) s.Color {
	if k == Filled {
		return p.WashChip
	}
	return s.Transparent
}

// Icon 画一颗 size×size 的单色图标。
func Icon(svg *ui.SVG, size float32, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Icon(svg, r, color)
	})
}

// IconButton 是 28×28 的幽灵图标键（工具栏上的刷新、设置）。
func IconButton(p Palette, label string, icon *ui.SVG, disabled bool, on func()) ui.Element {
	e := ui.ButtonBase().
		Style(s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(RadiusSM),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.WashHover)), s.Pressed(s.Background(p.WashSelected))).
		Label(label).Tooltip(label).Disabled(disabled)
	if on != nil {
		e.OnClick(on)
	}
	return e.Children(func() { Icon(icon, 16, p.InkSubtle) })
}

// ToolButton 是带文字的次要按钮（重启内核、刷新）。
func ToolButton(p Palette, label string, icon *ui.SVG, disabled bool, on func()) ui.Element {
	e := ui.Button("").
		Style(s.Height(28), s.Padding(0, 10), s.Gap(6), s.Radius(RadiusSM),
			s.Background(p.WashChip), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.WashSelected))).
		Label(label).Disabled(disabled)
	if on != nil {
		e.OnClick(on)
	}
	return e.Children(func() {
		if icon != nil {
			Icon(icon, 14, p.InkMuted)
		}
		ui.Text(label).Style(s.FontSize(TextBodySM), s.TextColor(p.InkMuted))
	})
}

// Button 是通用按钮：洗色底、可悬停、可按下。
func Button(p Palette, label string, disabled bool, on func()) ui.Element {
	e := ui.Button(label).
		Style(s.Height(30), s.Padding(0, 12), s.Radius(RadiusMD),
			s.Background(p.WashChip), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(p.WashSelected))).
		Disabled(disabled)
	if on != nil {
		e.OnClick(on)
	}
	return e
}

// PrimaryButton 是强调色的主操作，一屏最多一处。
func PrimaryButton(p Palette, label string, disabled bool, on func()) ui.Element {
	e := ui.PrimaryButton(label).
		Style(s.Height(30), s.Padding(0, 14), s.Radius(RadiusMD),
			s.Background(p.Accent), s.TextColor(p.AccentText),
			s.Hover(s.Background(p.AccentHover)), s.Pressed(s.Background(p.AccentPressed)),
			s.Cursor(s.CursorPointer)).
		Disabled(disabled)
	if on != nil {
		e.OnClick(on)
	}
	return e
}

// Chip 是一颗状态芯片：小圆点 + 文字，静息 WashChip，悬停 WashSelected。
func Chip(p Palette, label string, dot s.Color) ui.Element {
	return ui.Row().
		Style(s.Height(22), s.Padding(0, 9), s.Gap(6), s.Radius(RadiusPill),
			s.Background(p.WashChip), s.Align(s.Center), s.Hover(s.Background(p.WashSelected))).
		Children(func() {
			if dot.A > 0 {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(RadiusPill), s.Background(dot))
			}
			ui.Text(label).Style(s.FontSize(TextCaption), s.TextColor(p.InkMuted))
		})
}

// Kbd 是快捷键提示：一枚小小的键帽。
func Kbd(p Palette, text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(TextCaption), s.TextColor(p.InkTertiary),
		s.Padding(1, 5), s.Radius(RadiusXS), s.Background(p.WashKbd),
	)
}

// Checkbox 是勾选框：值和用户操作都在 signal 上，界面不再自己存一份。
func Checkbox(p Palette, value *ui.Signal[bool], label string) ui.Element {
	return ui.Checkbox(value, label).
		Style(s.FontSize(TextBodySM), s.TextColor(p.InkMuted), s.Gap(8),
			s.Hover(s.TextColor(p.Ink)))
}

// SegmentedText 是分段控件：静息 WashChip 轨道，选中项抬高一层。
func SegmentedText(p Palette, value *ui.Signal[int], labels ...string) ui.Element {
	return ui.Segmented(value, labels...).
		Style(s.Height(30), s.Padding(2), s.Gap(2), s.Radius(RadiusMD), s.Background(p.WashChip))
}

// ListRow 是列表里的一行：静息透明，悬停洗色，选中用强调淡染。
func ListRow(p Palette, selected bool, on func()) ui.Element {
	e := ui.Row().Style(s.Padding(0, 10), s.Height(32), s.Gap(8), s.Align(s.Center),
		s.Radius(RadiusSM), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(p.WashHover)))
	if selected {
		e.Style(s.Background(p.Selection))
	}
	if on != nil {
		e.OnClick(on)
	}
	return e
}

// Splitter 是一条 1px 分隔线。
func Splitter(p Palette) ui.Element {
	return ui.Box().Style(s.Width(1), s.Background(p.Hairline), s.Grow(0))
}

