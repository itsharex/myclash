package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 品牌色。全部落在官方 ui.Theme 的字段上——页面只用主题 token（t.Text、
// t.Surface、t.Border…），不再有第二套调色板。
func brandColors(dark bool) (ground, ink, inkMuted, accent, accentHover, accentPressed, hairline, wash, washStrong s.Color, danger, warning, success s.Color) {
	if dark {
		return s.Hex("#141418"), s.Hex("#f2f2f5"), s.Hex("#b6b6c0"),
			s.Hex("#6b93ff"), s.Hex("#82a3ff"), s.Hex("#5b82ee"),
			s.RGBA(255, 255, 255, 0.08), s.RGBA(255, 255, 255, 0.06), s.RGBA(255, 255, 255, 0.10),
			s.Hex("#ff6961"), s.Hex("#f0a33a"), s.Hex("#27a644")
	}
	return s.Hex("#eceef4"), s.Hex("#1d1d1f"), s.Hex("#6e6e78"),
		s.Hex("#3b6cf6"), s.Hex("#527ef7"), s.Hex("#2f5ddb"),
		s.RGBA(0, 0, 0, 0.07), s.RGBA(0, 0, 0, 0.04), s.RGBA(0, 0, 0, 0.07),
		s.Hex("#d93a35"), s.Hex("#c27b0f"), s.Hex("#22863a")
}

// theme 是本窗口的主题：官方 *ui.Theme，颜色来自品牌值，尺寸来自用户的密度
// 与字号设置。视图只读它，不再各自算颜色。
func (a *App) theme() *ui.Theme {
	th := ui.LightTheme()
	if a.dark {
		th = ui.DarkTheme()
	}
	ground, ink, inkMuted, accent, accentHover, accentPressed, hairline, wash, washStrong, danger, warning, success := brandColors(a.dark)
	th.Dark = a.dark
	th.Background = ground
	th.Text = ink
	th.TextMuted = inkMuted
	th.Border = hairline
	th.Accent, th.AccentHover, th.AccentPressed, th.AccentText = accent, accentHover, accentPressed, s.Hex("#ffffff")
	th.Danger, th.Warning, th.Success = danger, warning, success
	th.Surface, th.SurfaceHover, th.SurfacePressed = wash, washStrong, washStrong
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
