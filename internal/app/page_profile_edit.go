package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"myclash/internal/ui/acrylic"
)

func (a *App) openProfileEditor(uid string) {
	raw, err := a.profiles.Raw(uid)
	if err != nil {
		a.setError(err)
		return
	}
	buf := editor.NewBuffer(string(raw))
	buf.SetLanguage(editor.LanguageFor("profile.yaml"))
	a.baseEdit = &editor.State{Buffer: buf}
	a.baseUID = uid
}

func (a *App) pageProfileEditor(p acrylic.Palette) {
	meta, ok := a.profiles.CurrentMeta()
	name := a.baseUID
	if ok && meta.UID == a.baseUID {
		name = meta.Name
	}
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		if acrylic.Button(p, "返回", false).Clicked() {
			a.baseUID = ""
			a.baseEdit = nil
		}
		ui.Column().Style(s.Gap(2)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fsHead(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("编辑 %s", name).Style(s.FontSize(a.fsHead(22)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("保存后校验并重新应用；失败保留运行中配置").Style(s.FontSize(a.fs(12)), s.TextColor(p.InkSubtle))
		})
		ui.Spacer()
		if acrylic.PrimaryButton(p, "保存并应用", false).Clicked() {
			a.saveBaseProfile()
		}
	})
	a.errorBar(p)

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.baseEdit == nil {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有可编辑的内容。").Style(s.TextColor(p.InkMuted))
		return
	}
	// TODO(mygo 1.0): .Background(p.Code) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Height(560), s.Background(p.Code), s.Radius(8), s.Padding(10), s.Overflow(s.Clip)).Children(func() {
		editor.View(a.baseEdit).Fill()
	})
}

func (a *App) saveBaseProfile() {
	if a.baseEdit == nil || a.baseUID == "" {
		return
	}
	raw := a.baseEdit.Buffer.String()
	if err := a.profiles.SaveRaw(a.baseUID, []byte(raw)); err != nil {
		a.setError(err)
		return
	}
	uid := a.baseUID
	a.baseUID = ""
	a.baseEdit = nil
	if a.profiles.Selected() == uid && a.state.View().Started {
		a.restartCore()
	}
	a.invalidate()
}
