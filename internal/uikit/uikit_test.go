package uikit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestSurfaceAndControls 挂一次真实的视图，验证三件事：表面能挂载、控件回调
// 真的被点击、以及绑定里的信号读取没有落在绑定之外（retained 模式最容易犯的错）。
func TestSurfaceAndControls(t *testing.T) {
	p := For(false)
	enabled := ui.NewSignal(false)
	mode := ui.NewSignal(0)
	called := false

	type snap struct{ Started bool }
	store := ui.NewStore(snap{})
	started := store.Select(func(v *snap) bool { return v.Started })

	tt := ui.NewTester(func() {
		Ground(p)
		Card(p, OpacityDefault).Children(func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Text(func() string {
					if started.Get() {
						return "运行中"
					}
					return "已停止"
				})
				Button(p, "保存", false, func() { called = true })
				PrimaryButton(p, "启动", false, nil)
				Checkbox(p, enabled, "启用")
				SegmentedText(p, mode, "规则", "全局", "直连")
				Chip(p, "已连接", p.Success)
				Kbd(p, "Ctrl+K")
				SearchField(p, ui.NewSignal(""), "搜索")
				TextField(p, ui.NewSignal(""), TextFieldOptions{Label: "订阅", Description: "一行一个", Placeholder: "https://"})
			})
		})
	}, 480, 620)

	if err := tt.Click("保存"); err != nil {
		t.Fatalf("click 保存: %v", err)
	}
	if !called {
		t.Fatal("button callback did not run")
	}
	if err := tt.Click("启用"); err != nil {
		t.Fatalf("click 启用: %v", err)
	}
	if !enabled.Peek() {
		t.Fatalf("checkbox signal = %v, want true", enabled.Peek())
	}
	if err := tt.Click("全局"); err != nil {
		t.Fatalf("click 全局: %v", err)
	}
	if mode.Peek() != 1 {
		t.Fatalf("segmented index = %d, want 1", mode.Peek())
	}
	if !tt.HasText("已停止") {
		t.Fatalf("texts = %q, want 已停止", tt.Texts())
	}
	store.Update(func(v *snap) { v.Started = true })
	if !tt.HasText("运行中") {
		t.Fatalf("after store update texts = %q, want 运行中", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("signal reads outside bindings: %v", u)
	}
}
