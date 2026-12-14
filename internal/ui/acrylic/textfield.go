package acrylic

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// TextFieldOptions describes a settings input that belongs to the acrylic
	// layer: wash background, hairline border, focus accent, and a description
	// under the box so long hints cannot overlap the next row.
)

type TextFieldOptions struct {
	Label       string
	Description string
	Placeholder string
	Width       float32
	// FillWidth makes the field take the row's width, for long values such as
	// a proxy bypass list. Ignored when Width is set.
	FillWidth bool
}

func TextField(p Palette, value *string, o TextFieldOptions) ui.Element {
	col := ui.Column().Style(s.Gap(3))
	if o.Width > 0 {
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		col.Width(o.Width)
	} else if o.FillWidth {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		col.FillWidth()
	}
	col.Children(func() {
		if o.Label != "" {
			// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(p.Ink))
		}
		var in ui.Element
		// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Row().Style(s.Height(30), s.Align(s.Center), s.Padding(0, 8), s.Radius(RadiusSM), s.Background(p.WashChip)).Children(func() {
			in = ui.TextInputBase(value).Style(s.Grow(1), s.MinWidth(0)).Label(o.Label)
			if o.Placeholder != "" {
				in.Placeholder(o.Placeholder)
			}
		})
		edge := p.Hairline
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if in.Valid() && in.Focused() {
			edge = p.Accent
		} else if box.Hovered() {
			edge = p.HairlineStrong
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		box.Border(1, edge)
		if o.Description != "" {
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Description).Style(s.FontSize(10), s.TextColor(p.InkSubtle))
		}
	})
	return col
}
