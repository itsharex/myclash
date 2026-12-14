package acrylic

import (
	"fmt"
	"math"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette 是亚克力外观的全部颜色。字段按「层 → 洗色 → 线 → 墨 → 强调与语义
// → 阴影」排，每一组的规矩写在组头上。
//
// 读法只有一条：**层**（Ground / Card / Popover / Modal / Code）是不透明的面，
// 只许当一层的底；**洗色**（Wash*）是半透明的，只许当控件和条带的底。
// 把一支层色铺进卡片里，就是在磨砂上抠出一块实心挡板（见 SKILL.md 铁律一）。
type Palette struct {
	Dark bool

	// —— 层（不透明）——
	//
	// Ground 是窗口底：有系统材质时乘 GroundVeil 当薄纱盖在材质上，没有材质
	// 时实铺。Card 是工作卡的实色，按用户设的不透明度乘出来（CardFill）。
	// Popover / Modal 是浮层与模态，Code 是代码 / diff 画布 —— 这三处本来
	// 就是实的，不跟着透。
	Ground  s.Color
	Card    s.Color
	Popover s.Color
	Modal   s.Color
	Code    s.Color

	// —— 洗色阶梯（半透明，深色叠白、浅色叠黑）——
	//
	// 从轻到重：透明 → WashHover → WashChip → WashSelected。洗色是「在底下
	// 那层上叠一层明度」，不挑底：落在亚克力卡、实色弹窗、代码画布上都成立，
	// 所以共享控件一律只用它。WashKbd 是快捷键提示的底。
	WashHover    s.Color
	WashChip     s.Color
	WashSelected s.Color
	WashKbd      s.Color

	// —— 发丝线：1px，三档 ——
	Hairline         s.Color // 分割、芯片边、静息控件边
	HairlineStrong   s.Color // 输入框外框、悬停 / 选中控件边
	HairlineTertiary s.Color // 输入框悬停、弹窗外围

	// —— 墨：四档灰阶 ——
	Ink         s.Color // 标题、正文基准、选中项
	InkMuted    s.Color // 常规正文、按钮文字
	InkSubtle   s.Color // 元信息、未激活图标
	InkTertiary s.Color // 占位符、禁用、快捷键

	// —— 强调与语义 ——
	//
	// 强调只有一支蓝，全屏同时亮着的实心强调不超过 1~2 处（主按钮、勾上的
	// 勾选框）。Selection 是列表选中带（强调淡染），Focus 是键盘焦点圈。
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
	CardBorder  s.Color // 浅色卡片 / 浮层外沿那条 1px 硬边
	CardShadow  s.Color
	CardShadow2 s.Color
	FloatShadow s.Color
}

// Dark 是深色的一份。取值和 Gloss（v0.3.25 之后）逐值一致。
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
		HairlineStrong:   s.RGBA(255, 255, 255, 0.11),
		HairlineTertiary: s.RGBA(255, 255, 255, 0.16),

		Ink:         s.Hex("#ececf0"),
		InkMuted:    s.Hex("#a9a9b4"),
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
// 工具提示、菜单）用。必须在建任何控件之前 c.SetTheme —— 它只作用于之后
// 建的控件。
//
// Border 设成透明：框架自绘的控件一律不描边，边由这套组件自己按发丝线画。
// 代价是 ui.Split 那条线也没了 —— 能拖的缝用 Splitter。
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
		t.Scrollbar = s.RGBA(255, 255, 255, 0.16)
	} else {
		t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#ffffff"), s.Hex("#f7f7f9"), s.Hex("#eeeef1")
		t.Selection = s.RGBA(59, 108, 246, 0.25)
		t.Scrollbar = s.RGBA(0, 0, 0, 0.18)
	}
	return t
}

// 形状与字号 token。圆角六档、各绑一类组件，别跨着用。
const (
	RadiusXS   = 4.0  // 勾选框、极小标签、快捷键提示
	RadiusSM   = 6.0  // 幽灵按钮、芯片、分段单元、列表选中带
	RadiusMD   = 8.0  // 通用按钮、输入框、搜索栏、分段轨道
	RadiusLG   = 12.0 // 卡片、浮层、Composer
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

// TextScale lets the app scale the library's own text along with its pages.
//
// The pages size their text from the user's setting (app.fs), but this package
// used fixed tokens (TextButton 12.5, TextCaption 11…). Those two systems
// drifting apart is why a larger body font looked inconsistent: headings and
// paragraphs grew, buttons and chips stayed small. The app sets this once per
// layout, and every token below is read through T().
var textScale atomicFloat32

type atomicFloat32 struct {
	v atomic.Uint32
}

func (a *atomicFloat32) Store(f float32) { a.v.Store(math.Float32bits(f)) }
func (a *atomicFloat32) Load() float32   { return math.Float32frombits(a.v.Load()) }

// SetTextScale sets the factor applied to this package's text tokens. 1 keeps
// the design sizes.
func SetTextScale(f float32) {
	if f <= 0 || math.IsNaN(float64(f)) {
		f = 1
	}
	textScale.Store(f)
}

// T scales a text token by the current factor.
func T(size float32) float32 {
	f := textScale.Load()
	if f <= 0 {
		return size
	}
	return size * f
}
