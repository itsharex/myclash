package app

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
)

// fontPickerWidth keeps the closed picker from resizing as the name changes.
const fontPickerWidth = 260

// fontPicker renders a real drop-down for the UI font.
//
// It is MyGo's native menu (ui.Menu), which is the same mechanism the tray and
// context menus use, so the list can hold every font installed on the machine —
// hundreds of entries — and scrolls natively. The menu is built when it opens,
// so it reads the current family then; the closed button follows the settings
// signal instead of being rebuilt.
func (a *App) fontPicker(t *ui.Theme, onChange func()) {
	if a.fontChoices == nil {
		a.loadFontChoices()
	}

	button := ui.Row().Style(
		style.Gap(8), style.Align(style.Center), style.Height(32), style.Padding(0, 10),
		style.Width(fontPickerWidth), style.Radius(t.Radius),
		style.Background(t.Surface), style.BorderWidth(1), style.BorderColor(t.Border),
		style.Cursor(style.CursorPointer),
	)
	button.Children(func() {
		ui.Text(func() string { return a.fontChoiceLabel() }).
			Style(style.FontSize(bodyPx(t, 12)), style.TextColor(t.Text), style.SingleLine(true), style.Grow(1))
		// A caret so it reads as a drop-down rather than a button.
		ui.Text("▾").Style(style.FontSize(bodyPx(t, 11)), style.TextColor(t.TextMuted))
	})
	button.Menu(func(m *ui.Menu) {
		// "System default" first, then every installed family.
		m.Item("系统默认（跟随 Windows）").Checked(a.fontFamily == "").OnClick(func() {
			if a.fontFamily == "" {
				return
			}
			a.fontFamily = ""
			onChange()
		})
		m.Separator()
		for _, family := range a.fontChoices {
			family := family
			m.Item(family).Checked(strings.EqualFold(family, a.fontFamily)).OnClick(func() {
				a.fontFamily = family
				onChange()
			})
		}
	})
}

// fontChoiceLabel 是下拉框上显示的名字：读设置信号，所以改了字体它就跟着变。
func (a *App) fontChoiceLabel() string {
	set := a.us.Settings.Get()
	if set.UI.FontFamily == "" {
		return "系统默认"
	}
	return set.UI.FontFamily
}

// loadFontChoices reads the installed font families once.
//
// The list is cached for the process: installing a font while myclash runs is
// rare, and re-reading the registry on every frame is not free.
func (a *App) loadFontChoices() {
	families := platform.InstalledFonts()
	if len(families) == 0 {
		// Enumeration failed (a stripped Windows, or a non-Windows build with no
		// list): fall back to names that are safe to offer everywhere.
		families = []string{"Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", "Noto Sans SC", "Source Han Sans SC"}
	}
	out := make([]string, 0, len(families))
	for _, f := range families {
		f = strings.TrimSpace(f)
		if f == "" || strings.HasPrefix(f, "@") {
			continue
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	a.fontChoices = out
}

// systemFontLabel is the display name of the configured font family.
func (a *App) systemFontLabel() string {
	if a.fontFamily == "" {
		return "系统默认"
	}
	return a.fontFamily
}
