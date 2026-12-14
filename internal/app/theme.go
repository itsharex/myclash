package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 品牌色。全部落在官方 ui.Theme 的字段上——页面只用主题 token（t.Text、
// t.Surface、t.Border…），不再有第二套调色板。
func brandColors(dark bool) (ground, ink, inkMuted, accent, accentHover, accentPressed, hairline s.Color, danger, warning, success s.Color) {
	if dark {
		return s.Hex("#141418"), s.Hex("#f2f2f5"), s.Hex("#b6b6c0"),
			s.Hex("#6b93ff"), s.Hex("#82a3ff"), s.Hex("#5b82ee"),
			s.RGBA(255, 255, 255, 0.08),
			s.Hex("#ff6961"), s.Hex("#f0a33a"), s.Hex("#27a644")
	}
	// 浅色不是深色的反相：窗口浅灰、卡片纯白，墨要够黑、线要够实，
	// 否则压在磨砂上会糊成一片。
	return s.Hex("#e7eaf1"), s.Hex("#16171a"), s.Hex("#54565f"),
		s.Hex("#2f5fe0"), s.Hex("#4776ef"), s.Hex("#244fc4"),
		s.RGBA(0, 0, 0, 0.12),
		s.Hex("#c62f2a"), s.Hex("#a86400"), s.Hex("#1c7a33")
}

// theme 是本窗口的主题：官方 *ui.Theme，颜色来自品牌值，尺寸来自用户的密度
// 与字号设置。视图只读它，不再各自算颜色。
func (a *App) theme() *ui.Theme {
	th := ui.LightTheme()
	if a.dark {
		th = ui.DarkTheme()
	}
	ground, ink, inkMuted, accent, accentHover, accentPressed, hairline, danger, warning, success := brandColors(a.dark)
	th.Dark = a.dark
	th.Background = ground
	th.Text = ink
	th.TextMuted = inkMuted
	th.Border = hairline
	th.Accent, th.AccentHover, th.AccentPressed, th.AccentText = accent, accentHover, accentPressed, s.Hex("#ffffff")
	th.Danger, th.Warning, th.Success = danger, warning, success
	if a.dark {
		th.Surface = s.RGBA(255, 255, 255, 0.06)
		th.SurfaceHover = s.RGBA(255, 255, 255, 0.10)
		th.SurfacePressed = s.RGBA(255, 255, 255, 0.14)
	} else {
		// 浅色：窗口是一层偏白的磨砂，卡片再亮一档，彼此有层次但不刺眼。
		// 纯白会把材质彻底盖死，太透又会露出深色壁纸变成"脏灰"。
		th.Surface = s.RGBA(255, 255, 255, 0.82)
		th.SurfaceHover = s.RGBA(255, 255, 255, 0.96)
		th.SurfacePressed = s.RGBA(230, 233, 241, 0.96)
	}
	if a.dark {
		th.Selection = s.RGBA(107, 147, 255, 0.25)
		th.Focus = s.RGBA(107, 147, 255, 0.65)
	} else {
		th.Selection = s.RGBA(59, 108, 246, 0.16)
		th.Focus = s.RGBA(59, 108, 246, 0.55)
	}

	set := a.settings.Get()
	// Sizes are calibrated for a 100% display at 125% Windows scaling (the
	// common case) — "comfortable" used to be 13.5px and still read as cramped,
	// which made the density switch feel like "small" vs "smaller".
	if set.UI.Density == "compact" {
		th.Spacing = 3
		th.Radius = 6
	} else {
		th.Spacing = 5
		th.Radius = 9
	}
	// The theme's FontSize is the base for elements that do not set their own
	// size. Do NOT also multiply it by the user's setting: the pages call fs()
	// for their own sizes, and scaling both compounded to absurd values.
	th.FontSize = 11 * a.fontFactor()
	if set.UI.FontFamily != "" {
		th.Font = set.UI.FontFamily
	}
	return th
}
