package uikit

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// —— 用户设置：模糊档位与不透明度 ——

// Blur 是窗口材质的模糊档位，存进配置的就是这个 id。
type Blur string

const (
	BlurNone   Blur = "none"   // 不挂材质：窗口底实铺
	BlurSubtle Blur = "subtle" // 侧栏材质（默认）
	BlurMedium Blur = "medium" // 浮层材质
	BlurDeep   Blur = "deep"   // Acrylic（Windows 11）/ HUD（macOS）
)

// Blurs 是设置里分段控件的顺序。
var Blurs = []Blur{BlurNone, BlurSubtle, BlurMedium, BlurDeep}

// NormalizeBlur 把不认识的档位（旧配置、手改的文件）收敛回 subtle：模糊档位
// 只影响观感，不值得为一条坏值让窗口没有材质。
func NormalizeBlur(id string) Blur {
	switch b := Blur(id); b {
	case BlurNone, BlurSubtle, BlurMedium, BlurDeep:
		return b
	}
	return BlurSubtle
}

// Vibrancy 把档位映射到 MyGo 的窗口材质。
func (b Blur) Vibrancy() mygo.Vibrancy {
	switch NormalizeBlur(string(b)) {
	case BlurNone:
		return mygo.VibrancyNone
	case BlurMedium:
		return mygo.VibrancyPopover
	case BlurDeep:
		return mygo.VibrancyAcrylic
	}
	return mygo.VibrancySidebar
}

// 工作卡的不透明度：0% 是完全透明，100% 是实色。
const (
	OpacityMin     = 0.0
	OpacityMax     = 1.0
	OpacityDefault = 0.80
)

// NormalizeOpacity 把负数（没设过）当默认值，越界的收进 [OpacityMin, OpacityMax]。
func NormalizeOpacity(v float64) float64 {
	if v < 0 {
		return OpacityDefault
	}
	return min(max(v, OpacityMin), OpacityMax)
}

// Window 填好 mygo.WindowOptions 里外观那几项：透明底（合成器才能把背后的
// 内容磨砂进来）、第一帧之前露出的底色、材质档位。
func Window(o *mygo.WindowOptions, dark bool, blur Blur) {
	o.Transparent = true
	o.BackgroundColor = hexOf(For(dark).Ground)
	o.Vibrancy = blur.Vibrancy()
}

// —— 层 ——

// GroundVeil 是窗口底那层主题色薄纱的不透明度：材质跟的是系统外观，不能把
// 底色整个交给它，侧栏的次要文字要压在 4.5:1 以上。
const GroundVeil = 0.65

// GroundColor 是窗口底这一帧的颜色：有材质时是薄纱，没有材质时实铺。
func GroundColor(p Palette, vibrancy bool) s.Color {
	if vibrancy {
		return p.Ground.Alpha(GroundVeil)
	}
	return p.Ground
}

// Ground 把窗口底铺在根上。侧栏直接坐在它上面，不再自己铺色。
func Ground(p Palette) {
	c := ui.Current()
	half := c.Vibrancy()
	// 有没有系统材质要跟着走：绑定的样式比读一次更准确，窗口换外观时也成立。
	c.Root().Style(s.Background(func() s.Color { return GroundColor(p, half.Get()) }))
}

// CardFill 是工作卡的底：Card 乘用户设的不透明度（先 NormalizeOpacity）。
func CardFill(p Palette, opacity float64) s.Color {
	return p.Card.Alpha(float32(NormalizeOpacity(opacity)))
}

// CardGap 是工作卡离窗口边的距离；卡片圆角按它和窗口圆角同心（CardRadius）。
const CardGap = 8

// Card 起一张工作卡：一列，铺 CardFill，圆角与窗口同心，裁住里面的条带，
// 外沿一圈抬升。卡片里的面板、列表都不要再铺底。
func Card(p Palette, opacity float64) ui.Element {
	radius := CardRadius(runtime.GOOS)
	card := ui.Column().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Background(CardFill(p, opacity)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: p.CardShadow}, s.BoxShadow{Y: 12, Blur: 32, Color: p.CardShadow2}),
	)
	if !p.Dark {
		card.Style(s.BorderWidth(1), s.BorderColor(p.CardBorder))
	}
	return card
}

// GlassSurface 给元素挂上官方 glass 材质：窗口没有系统磨砂时用它兜底，
// 免得 "glass" 预设塌成一块平的透明窗口。
func GlassSurface(e ui.Element) ui.Element {
	return e.Material(glass.Glass{Style: glass.Regular})
}

// Panel 是卡片里的一个分区：不铺底，只有一条上边线。
func Panel(p Palette, opacity float64) ui.Element {
	return ui.Column().Style(s.Gap(8), s.Padding(12, 14), s.BorderWidth(0, 1, 0, 0), s.BorderColor(p.Hairline))
}

// Raised 给已经成形的元素加一层抬升：卡片外沿的那圈阴影。
func Raised(e ui.Element, p Palette) ui.Element {
	return e.Style(s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: p.CardShadow}, s.BoxShadow{Y: 10, Blur: 28, Color: p.CardShadow2}))
}

// Floating 是浮层（下拉、气泡）的抬升：比卡片更高、更软。
func Floating(e ui.Element, p Palette) ui.Element {
	return e.Style(s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: p.FloatShadow}, s.BoxShadow{Y: 2, Blur: 6, Color: p.CardShadow}))
}

// PopoverSurface 把浮层铺成实色：浮层压在磨砂上，必须自己挡住下面的内容。
func PopoverSurface(e ui.Element, p Palette) ui.Element {
	return e.Style(s.Background(p.Popover), s.Radius(RadiusLG), s.BorderWidth(1), s.BorderColor(p.Hairline))
}

// Modal 是一层模态：背板压暗，面板实色居中。
//
// 开合由 *ui.Signal[bool] 驱动 —— 1.0 的对话框自己跟着信号显示和消失，不再
// 需要调用方每帧问一次 open。
func Modal(p Palette, open *ui.Signal[bool], fn func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.45)))
		panel.Style(
			s.Width(s.Auto),
			s.Height(s.Auto),
			s.Padding(18),
			s.Radius(RadiusXL),
			s.Background(p.Modal),
			s.BorderWidth(1),
			s.BorderColor(p.Hairline),
			s.Shadow(s.BoxShadow{Y: 20, Blur: 60, Color: p.FloatShadow}),
		).Children(fn)
	})
}

// HoverMotion 是悬停过渡的时长：短到不像动画，长到不闪。
const HoverMotion = 120 * time.Millisecond

// Fade 给元素挂一条颜色/阴影的过渡。1.0 里过渡是样式属性（ui.Animate），
// 不是每帧插值，所以它只影响之后的变化，不改变当前外观。
func Fade(e ui.Element) ui.Element {
	return e.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: HoverMotion}}))
}

// WindowRadius 是窗口圆角：Windows 11 是 8，Windows 10 与 macOS 更大。
func WindowRadius(goos string) float32 {
	switch goos {
	case "windows":
		return 8
	case "darwin":
		return 12
	}
	return 8
}

// CardRadius 让卡片圆角与窗口同心：比窗口小一个 CardGap，看起来是一张浮在
// 窗口里的卡，不是贴边的第二层窗口。
func CardRadius(goos string) float32 {
	if r := WindowRadius(goos) - CardGap; r > 4 {
		return r
	}
	return 8
}
