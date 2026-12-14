package acrylic

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	iconFiles   = Lucide(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	iconHistory = Lucide(`<circle cx="12" cy="12" r="3"/><line x1="3" x2="9" y1="12" y2="12"/><line x1="15" x2="21" y1="12" y2="12"/>`)
	iconTerm    = Lucide(`<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>`)
	iconRefresh = Lucide(`<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>`)
	iconFetch   = Lucide(`<path d="M12 13v8l-4-4"/><path d="m12 21 4-4"/><path d="M4.393 15.269A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.436 8.284"/>`)
)

// GalleryState 是样板间里那些控件的状态。零值可用（宽度和不透明度取默认）。
type GalleryState struct {
	Opacity  float64 // 工作卡不透明度，0 = 默认 80%
	View     int     // 图标分段
	Mode     int     // 文字分段
	Reviewed bool
	Amend    bool
	Query    string
	Filter   string
	ListW    float32
	Selected int
	Dialog   bool
}

// Gallery 是整套组件的样板间：窗口底 + 侧栏 + 一张工作卡，每种组件摆一份，
// 外加一块按设计保持不透明的代码画布作对照。新项目照它搭外壳；改了组件，
// 跑 acrylic_test 的截图看一眼（ACRYLIC_SHOT=目录）。
func Gallery(p Palette, s *GalleryState) {
	c := ui.Current()
	c.SetTheme(Theme(p))
	if s.ListW == 0 {
		s.ListW = 220
	}
	Ground(p)
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		// 侧栏：直接坐在窗口底上，不铺底。
		ui.Column().Style(style.Width(240), style.NoShrink(true), style.Height(style.Fill), style.Padding(16, 10), style.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("分支").Style(style.FontSize(10.5), style.FontWeight(style.Weight(WeightSemibold)), style.TextColor(p.InkSubtle))
			SearchField(p, &s.Filter, "筛选分支")
			for i, name := range []string{"main", "feature/acrylic", "release/v1"} {
				Row(p, i == s.Selected).Label(name).Children(func() {
					// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(style.FontSize(T(TextBodySM)), style.TextColor(p.InkMuted), style.Grow(1))
					if i == 0 {
						Chip(p, "HEAD", p.Ink)
					}
				})
			}
		})

		ui.Column().Style(style.Grow(1), style.Height(style.Fill), style.Padding(CardGap)).Children(func() {
			Card(p, s.Opacity).Children(func() {
				// 工具栏：坐在卡片上，不铺底。
				ui.Row().Style(style.Height(44), style.NoShrink(true), style.Width(style.Fill), style.Padding(0, 10), style.Gap(8), style.Align(style.Center)).Children(func() {
					SegmentedIcons(p, &s.View,
						Segment{"改动", iconFiles}, Segment{"历史", iconHistory}, Segment{"终端", iconTerm})
					SegmentedText(p, &s.Mode, "统一", "并排")
					ui.Spacer()
					ToolButton(p, "抓取", iconFetch, false)
					IconButton(p, "刷新", iconRefresh, false)
				})
				HeaderStrip(p).Label("栏头").Children(func() {
					Chip(p, "M", p.Warning)
					// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("acrylic/controls.go").Style(style.Font("monospace"), style.FontSize(T(TextBodySM)), style.TextColor(p.Ink))
					ui.Spacer()
					Checkbox(p, &s.Reviewed, "已 review")
				})
				ui.Row().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
					// 列表栏：不铺底，和右边靠那条分隔条分家。
					// TODO(mygo 1.0): .Width(s.ListW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(s.ListW), style.NoShrink(true), style.Height(style.Fill), style.Padding(8), style.Gap(4)).Children(func() {
						SearchField(p, &s.Query, "筛选文件")
						for i, f := range []string{"acrylic.go", "tokens.go", "controls.go"} {
							Row(p, i == 2).Label(f).Children(func() {
								// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(f).Style(style.FontSize(T(TextBodySM)), style.TextColor(p.Ink), style.Grow(1))
								// TODO(mygo 1.0): .TextColor(p.Success) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text("+12").Style(style.FontSize(T(TextCaption)), style.TextColor(p.Success))
							})
						}
					})
					Splitter(p, &s.ListW, 160, 360, 220, true)
					ui.Column().Style(style.Grow(1), style.Height(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
						ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
							// TODO(mygo 1.0): this handler changes s.Dialog, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
							PrimaryButton(p, "提交", false).OnClick(func() {
								s.Dialog = true
							})
							Button(p, "取消", false)
							Button(p, "不可用", true)
							Kbd(p, "⌘↵")
						})
						ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
							Chip(p, "main", p.Accent)
							Chip(p, "origin/main", p.Success)
							Chip(p, "v1.0", p.Warning)
							Checkbox(p, &s.Amend, "修改上次提交")
						})
						// 代码画布：按设计保持不透明（增删淡染从背景色现算）。
						// TODO(mygo 1.0): .Background(p.Code) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Border(p.Hairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.Radius(RadiusMD), style.Background(p.Code), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Padding(12), style.Gap(4)).
							Label("代码画布").Children(func() {
							for _, line := range []string{"func main() {", "\tacrylic.Gallery(c, p, &s)", "}"} {
								// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(line).Style(style.Font("monospace"), style.FontSize(T(TextBodySM)), style.TextColor(p.Ink))
							}
						})
					})
				})
				FooterStrip(p).Label("页脚").Children(func() {
					// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("总计").Style(style.FontSize(T(TextCaption)), style.TextColor(p.InkSubtle))
					// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("+36 −4").Style(style.Font("monospace"), style.FontSize(T(TextCaption)), style.TextColor(p.InkMuted))
				})
			})
		})
	})

	Modal(p, &s.Dialog, func() {
		// TODO(mygo 1.0): .TextColor(p.Ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("对话框是实色浮层").Style(style.FontSize(16), style.FontWeight(style.Weight(WeightSemibold)), style.TextColor(p.Ink))
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("里面的控件照样用洗色：洗色不挑底。").Style(style.FontSize(T(TextBodySM)), style.TextColor(p.InkMuted))
		ui.Row().Style(style.Gap(8)).Children(func() {
			ui.Spacer()
			Button(p, "关闭", false).OnClick(func() {
				s.Dialog = false
			})
		})
	})
}
