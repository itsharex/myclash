package uistate

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"myclash/internal/core"
)

// TestPublishGranularity 是这层的核心承诺：一个域变化，只唤醒读这个域的绑定。
// 这条测试挂的就是最容易被"整份快照塞进一个 Store"破坏的性质。
func TestPublishGranularity(t *testing.T) {
	st := New()

	modeCalls := 0
	modeLabel := ui.NewMemo(func() string {
		modeCalls++
		return st.Mode.Get()
	})
	if got := modeLabel.Get(); got != "" {
		t.Fatalf("initial mode = %q", got)
	}

	st.Publish(core.Snapshot{Mode: "rule"})
	if got := modeLabel.Get(); got != "rule" || modeCalls != 2 {
		t.Fatalf("mode = %q calls = %d, want rule/2", got, modeCalls)
	}

	// 只动流量：不应重算 mode 的派生值。
	st.Publish(core.Snapshot{Mode: "rule", Up: 1024, Down: 2048})
	if got := modeLabel.Get(); got != "rule" {
		t.Fatalf("mode = %q", got)
	}
	if modeCalls != 2 {
		t.Fatalf("mode memo recomputed on unrelated change: calls = %d", modeCalls)
	}
	if st.Up.Peek() != 1024 || st.Down.Peek() != 2048 {
		t.Fatalf("traffic = %d/%d", st.Up.Peek(), st.Down.Peek())
	}

	// 标量没变就不该通知：再发一次同样的值，计数不动。
	st.Publish(core.Snapshot{Mode: "rule", Up: 1024, Down: 2048})
	if modeCalls != 2 {
		t.Fatalf("unchanged value woke readers: calls = %d", modeCalls)
	}
}
