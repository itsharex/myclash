package app

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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
	a.us.EditorUID.Set(uid)
	a.invalidate()
}

func (a *App) pageProfileEditor() {
	t := a.theme()
	meta, ok := a.profiles.CurrentMeta()
	name := a.us.EditorUID.Peek()
	if ok && meta.UID == a.us.EditorUID.Peek() {
		name = meta.Name
	}
	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		ui.Button("返回").OnClick(func() {
			a.us.EditorUID.Set("")
			a.baseEdit = nil
			a.invalidate()
		})
		ui.Column().Style(style.Gap(2)).Children(func() {
			ui.Text("编辑 "+name).Style(style.FontSize(headPx(t, 22)), style.FontWeight(style.Bold), style.TextColor(t.Text))
		})
		ui.Spacer()
		ui.PrimaryButton("保存并应用").OnClick(a.saveBaseProfile)
	})
	errorLine(t, func() string { return a.us.ErrMsg.Get() })

	if a.baseEdit == nil {
		ui.Text("没有可编辑的内容。").Style(style.TextColor(t.TextMuted))
		return
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		editor.View(a.baseEdit).Style(style.Width(style.Fill), style.Height(style.Fill))
	})
}

func (a *App) saveBaseProfile() {
	if a.baseEdit == nil || a.us.EditorUID.Peek() == "" {
		return
	}
	raw := a.baseEdit.Buffer.String()
	if err := a.profiles.SaveRaw(a.us.EditorUID.Peek(), []byte(raw)); err != nil {
		a.setError(err)
		return
	}
	uid := a.us.EditorUID.Peek()
	a.us.EditorUID.Set("")
	a.baseEdit = nil
	if a.profiles.Selected() == uid && a.us.Started.Get() {
		a.restartCore()
	}
	a.invalidate()
}
