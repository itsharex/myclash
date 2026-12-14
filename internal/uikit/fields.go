package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions 描述一个设置项输入框：洗色底、发丝边框、焦点强调色，
// 说明文字放在框下面，长提示不会压到下一行。
type TextFieldOptions struct {
	Label       string
	Description string
	Placeholder string
	Width       float32
	// FillWidth 让输入框占满一行，给代理绕过列表这类长值用；Width 非零时忽略。
	FillWidth bool
}

// TextField 是带标签和说明的文本输入。
func TextField(p Palette, value *ui.Signal[string], o TextFieldOptions) ui.Element {
	col := ui.Column().Style(s.Gap(3))
	if o.Width > 0 {
		col.Style(s.Width(o.Width))
	} else if o.FillWidth {
		col.Style(s.Width(s.Fill))
	}
	col.Children(func() {
		if o.Label != "" {
			ui.Text(o.Label).Style(s.FontSize(TextCaption), s.FontWeight(s.Bold), s.TextColor(p.Ink))
		}
		in := ui.TextInput(value)
		if o.Placeholder != "" {
			in.Placeholder(o.Placeholder)
		}
		in.Style(
			s.Height(30), s.Padding(0, 10), s.Radius(RadiusMD), s.FontSize(TextBodySM),
			s.Background(p.WashChip), s.TextColor(p.Ink),
			s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Hover(s.BorderColor(p.HairlineStrong)),
			s.FocusVisible(s.BorderColor(p.Focus)),
		)
		if o.Description != "" {
			ui.Text(o.Description).Style(s.FontSize(TextCaption), s.TextColor(p.InkTertiary))
		}
	})
	return col
}

// SearchField 是一条搜索栏：输入框贴在行里，占满剩余宽度。
func SearchField(p Palette, value *ui.Signal[string], placeholder string) ui.Element {
	in := ui.TextInput(value).Placeholder(placeholder)
	return in.Style(
		s.Height(30), s.Padding(0, 10), s.Radius(RadiusPill), s.FontSize(TextBodySM),
		s.Background(p.WashChip), s.TextColor(p.Ink), s.Grow(1),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.FocusVisible(s.BorderColor(p.Focus)),
	)
}
