package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"myclash/internal/config"
	"myclash/internal/core"
	"myclash/internal/settings"
	"myclash/internal/uistate"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	st, err := settings.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := config.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{
		dataDir:  dir,
		settings: st,
		profiles: ps,
		state:    core.NewState(),
		us:       uistate.New(),
		dark:     true,
		cancel:   func() {},
	}
	// 真窗口会在第一帧前发布一次；测试没有窗口，手动补这一下。
	a.publishAll()
	return a
}

// page 让测试停在某一页：导航是 a.us.Page 一支信号，侧栏写它、外壳跟着它切换。
func page(a *App, id string) { a.us.Page.Set(id) }

func TestViewRendersOverview(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("概览") {
		t.Fatalf("overview title missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("欢迎使用 myclash") {
		t.Fatalf("welcome missing; texts=%q", tt.Texts())
	}
}

func TestViewProfilesEmptyState(t *testing.T) {
	a := newTestApp(t)
	page(a, "profiles")
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("添加订阅") || !tt.HasText("导入本地 YAML") {
		t.Fatalf("profiles actions missing; texts=%q", tt.Texts())
	}
}

func TestViewSettings(t *testing.T) {
	a := newTestApp(t)
	page(a, "settings")
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("设置") || !tt.HasText("外观") || !tt.HasText("内核") {
		t.Fatalf("settings sections missing; texts=%q", tt.Texts())
	}
}

func TestViewOverviewWithProfile(t *testing.T) {
	a := newTestApp(t)
	if _, err := a.profiles.AddLocal("demo", []byte("proxies: []\nrules:\n  - MATCH,DIRECT\n")); err != nil {
		t.Fatal(err)
	}
	a.state.SetStarted(true)
	a.publishAll()
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("当前配置") || !tt.HasText("启动内核") && !tt.HasText("停止内核") {
		t.Fatalf("overview cards missing; texts=%q", tt.Texts())
	}
}

func TestViewSettingsHasOneNav(t *testing.T) {
	a := newTestApp(t)
	page(a, "settings")
	tt := ui.NewTester(a.view, 1180, 760)
	n := 0
	for _, s := range tt.Texts() {
		if s == "托盘" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("settings nav duplicated (托盘): %d, texts=%q", n, tt.Texts())
	}
}

func TestViewDNSIsSettings(t *testing.T) {
	a := newTestApp(t)
	page(a, "dns")
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("启用 DNS 覆盖") || tt.HasText("查询结果会显示在这里。") {
		t.Fatalf("dns page wrong; texts=%q", tt.Texts())
	}
}

func TestViewTUNPage(t *testing.T) {
	a := newTestApp(t)
	page(a, "tun")
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("启用虚拟网卡") || !tt.HasText("诊断") {
		t.Fatalf("TUN page missing; texts=%q", tt.Texts())
	}
}

func TestViewAppearanceModes(t *testing.T) {
	a := newTestApp(t)
	page(a, "settings")
	a.us.SettingsSection.Set(1) // appearance
	tt := ui.NewTester(a.view, 1180, 760)
	for _, want := range []string{"液态玻璃", "实色", "主题", "密度"} {
		if !tt.HasText(want) {
			t.Fatalf("appearance missing %q; texts=%q", want, tt.Texts())
		}
	}
	// 已删除：完全透明的材质、失效的单色侧栏开关、没有可见效果的不透明度滑块。
	for _, gone := range []string{"面板不透明度", "侧栏图标使用单色", "混合"} {
		if tt.HasText(gone) {
			t.Fatalf("legacy appearance option %q still shown", gone)
		}
	}
	for _, txt := range tt.Texts() {
		if txt == "透明" {
			t.Fatal("legacy material option 透明 still shown as a segment")
		}
	}
}
