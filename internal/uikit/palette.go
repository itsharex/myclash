// Package uikit 是应用在 MyGo 1.0 保留模式下的外观层：颜色 token（Palette）、
// 层与表面（Ground / Card / Popover / Modal）、以及一小组控件。
//
// 它不复制框架的渲染逻辑：表面与磨砂交给官方 plugins/glass，样式交给 style
// 包，控件建在官方 ui 控件之上。这里的价值只有两件——统一语义色，和让应用
// 的调用点不必各自记住一套间距/圆角/状态规则。
package uikit

import (
	"fmt"
	"math"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette 是外观的全部颜色。字段按「层 → 洗色 → 线 → 墨 → 强调与语义 →
// 阴影」排，每一组的规矩写在组头上。
//
// 读法只有一条：**层**（Ground / Card / Popover / Modal / Code）是不透明的面，
// 只许当一层的底；**洗色**（Wash*）是半透明的，只许当控件和条带的底。
// 把一支层色铺进卡片里，就是在磨砂上抠出一块实心挡板。
type Palette struct {
	Dark bool

	// —— 层（不透明）——
	Ground  s.Color
	Card    s.Color
	Popover s.Color
	Modal   s.Color
	Code    s.Color

	// —— 洗色阶梯（半透明，深色叠白、浅色叠黑）——
	WashHover    s.Color
	WashChip     s.Color
	WashSelected s.Color
	WashKbd      s.Color

	// —— 发丝线：1px，三档 ——
	Hairline         s.Color
	HairlineStrong   s.Color
	HairlineTertiary s.Color

	// —— 墨：四档灰阶 ——
	Ink         s.Color
	InkMuted    s.Color
	InkSubtle   s.Color
	InkTertiary s.Color

	// —— 强调与语义 ——
	Accent        s.Color
	AccentHover   s.Color
	AccentPressed s.Color
	AccentText    s.Color
	Selection     s.Color
	Focus         s.Color
	Success       s.Color
	Warning       s.Color
	Danger        s.Color

	// —— 阴影与硬边 ——
	CardBorder  s.Color
	CardShadow  s.Color
	CardShadow2 s.Color
	FloatShadow s.Color
}

// Dark 是深色的一份。
func Dark() Palette {
	return Palette{
		Dark:    true,
		Ground:  s.Hex("#141418"),
		Card:    s.Hex("#232328"),
		Popover: s.Hex("#232327"),
		Modal:   s.Hex("#2b2b31"),
		Code:    s.Hex("#232328"),

		WashHover:    s.RGBA(255, 255, 255, 0.05),
		WashChip:     s.RGBA(255, 255, 255, 0.07),
		WashSelected: s.RGBA(255, 255, 255, 0.10),
		WashKbd:      s.RGBA(255, 255, 255, 0.06),

		Hairline:         s.RGBA(255, 255, 255, 0.07),
		HairlineStrong:   s.RGBA(255, 255, 255, 0.13),
		HairlineTertiary: s.RGBA(255, 255, 255, 0.17),

		Ink:         s.Hex("#f2f2f5"),
		InkMuted:    s.Hex("#b6b6c0"),
		InkSubtle:   s.Hex("#83838f"),
		InkTertiary: s.Hex("#656570"),

		Accent:        s.Hex("#6b93ff"),
		AccentHover:   s.Hex("#82a3ff"),
		AccentPressed: s.Hex("#5b82ee"),
		AccentText:    s.Hex("#ffffff"),
		Selection:     s.RGBA(107, 147, 255, 0.14),
		Focus:         s.RGBA(107, 147, 255, 0.65),
		Success:       s.Hex("#27a644"),
		Warning:       s.Hex("#f0a33a"),
		Danger:        s.Hex("#ff6961"),

		CardBorder:  s.RGBA(255, 255, 255, 0.08),
		CardShadow:  s.RGBA(0, 0, 0, 0.35),
		CardShadow2: s.RGBA(0, 0, 0, 0.20),
		FloatShadow: s.RGBA(0, 0, 0, 0.45),
	}
}

// Light 是浅色的一份：窗口是「灰的」，卡片才是「白的」。
func Light() Palette {
	return Palette{
		Ground:  s.Hex("#eceef4"),
		Card:    s.Hex("#ffffff"),
		Popover: s.Hex("#ffffff"),
		Modal:   s.Hex("#ffffff"),
		Code:    s.Hex("#ffffff"),

		WashHover:    s.RGBA(0, 0, 0, 0.04),
		WashChip:     s.RGBA(0, 0, 0, 0.045),
		WashSelected: s.RGBA(0, 0, 0, 0.07),
		WashKbd:      s.RGBA(0, 0, 0, 0.04),

		Hairline:         s.RGBA(0, 0, 0, 0.06),
		HairlineStrong:   s.RGBA(0, 0, 0, 0.10),
		HairlineTertiary: s.RGBA(0, 0, 0, 0.14),

		Ink:         s.Hex("#1d1d1f"),
		InkMuted:    s.Hex("#6e6e78"),
		InkSubtle:   s.Hex("#8d8d97"),
		InkTertiary: s.Hex("#a3a3ad"),

		Accent:        s.Hex("#3b6cf6"),
		AccentHover:   s.Hex("#527ef7"),
		AccentPressed: s.Hex("#2f5ddb"),
		AccentText:    s.Hex("#ffffff"),
		Selection:     s.RGBA(59, 108, 246, 0.12),
		Focus:         s.RGBA(59, 108, 246, 0.55),
		Success:       s.Hex("#22863a"),
		Warning:       s.Hex("#c27b0f"),
		Danger:        s.Hex("#d93a35"),

		CardBorder:  s.RGBA(0, 0, 0, 0.07),
		CardShadow:  s.RGBA(0, 0, 0, 0.07),
		CardShadow2: s.RGBA(0, 0, 0, 0.035),
		FloatShadow: s.RGBA(20, 20, 40, 0.14),
	}
}

// For 按明暗取一份。
func For(dark bool) Palette {
	if dark {
		return Dark()
	}
	return Light()
}

// Theme 是和调色板配套的框架主题，给框架自绘的控件（输入框光标、滚动条、
// 工具提示、菜单）用。必须在建任何控件之前 SetTheme —— 它只作用于之后建的
// 控件：在 1.0 里视图只跑一次，所以这一步只会发生一次。
func Theme(p Palette) *ui.Theme {
	t := ui.LightTheme()
	if p.Dark {
		t = ui.DarkTheme()
	}
	t.Background = p.Card
	t.Border = s.Transparent
	t.Text = p.Ink
	t.TextMuted = p.InkMuted
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = p.Accent, p.AccentHover, p.AccentPressed, p.AccentText
	t.Danger, t.Warning, t.Success = p.Danger, p.Warning, p.Success
	t.Focus = p.Focus
	t.Radius = RadiusMD
	if p.Dark {
		t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#404047"), s.Hex("#4a4a52"), s.Hex("#52525a")
		t.Selection = s.RGBA(107, 147, 255, 0.25)
	} else {
		t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#ffffff"), s.Hex("#f7f7f9"), s.Hex("#eeeef1")
		t.Selection = s.RGBA(59, 108, 246, 0.25)
	}
	return t
}

// 形状与字号 token。圆角六档、各绑一类组件，别跨着用。
const (
	RadiusXS   = 4.0  // 勾选框、极小标签、快捷键提示
	RadiusSM   = 6.0  // 幽灵按钮、芯片、分段单元、列表选中带
	RadiusMD   = 8.0  // 通用按钮、输入框、搜索栏、分段轨道
	RadiusLG   = 12.0 // 卡片、浮层
	RadiusXL   = 16.0 // 模态
	RadiusPill = 9999.0

	TextButton  = 12.5
	TextCaption = 11.0
	TextBodySM  = 12.0

	WeightMedium   = 500
	WeightSemibold = 600
)

// hexOf 把颜色写成 "#rrggbb"（WindowOptions.BackgroundColor 要 CSS 语法）。
func hexOf(c s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// textScale 让本包自己的字号跟着应用的字号设置走。应用在每次布局前设一次，
// 所有 token 都经 T() 读。
var textScale atomic.Uint32

// SetTextScale 设置本包字号 token 的缩放系数，1 保持设计尺寸。
func SetTextScale(f float32) {
	if f <= 0 || math.IsNaN(float64(f)) {
		f = 1
	}
	textScale.Store(math.Float32bits(f))
}

// TextScale 返回当前缩放系数；没设过返回 1。
func TextScale() float32 {
	f := math.Float32frombits(textScale.Load())
	if f <= 0 {
		return 1
	}
	return f
}

// T 按当前系数缩放一个字号 token。
func T(size float32) float32 { return size * TextScale() }
