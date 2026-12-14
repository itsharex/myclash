package app

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"myclash/internal/platform"
)

// The diagnostics page lists every Wintun device on the machine, with the one
// this app uses marked, and deletes only what the user picks.
//
// This is deliberately the only place devices that are not ours can be deleted,
// and it is always a direct action on a specific device the user picked. The
// automatic paths (start, stop, quit) touch only the single name this app wrote
// into its config, so a leftover device from another client can never be removed
// by accident.
//
// All of it is plain Win32 through internal/platform: no PowerShell, no pnputil,
// no helper process, and no UAC prompt beyond the one the app already has.

// tunDevices caches the device list for the diagnostics panel. Enumeration is a
// few milliseconds, but the window redraws at frame rate.
type tunDeviceList struct {
	at         time.Time
	devices    []platform.TunDevice
	err        error
	refreshing bool
}

const tunDeviceListTTL = 1500 * time.Millisecond

// 页面上读的两支信号：设备列表与枚举错误。枚举在工作线程上跑，结果经
// updateUI 回到界面，再由这里发布。
var (
	tunDeviceRows = ui.NewSignalFunc([]platform.TunDevice(nil), sameTunDevices)
	tunDeviceErr  = ui.NewSignal("")
)

func sameTunDevices(a, b []platform.TunDevice) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// tunDevices returns the cached device list and refreshes it on a worker.
//
// Enumeration goes through SetupAPI. With another TUN client holding the
// Wintun driver that call can block for a long time, and this function is
// called from the page's view, i.e. the UI thread. It must never wait for the
// system: return what is cached (or nothing on the first frame) and let the
// refresh publish the list when it finishes.
func (a *App) tunDevices() ([]platform.TunDevice, error) {
	a.mu.Lock()
	cached := a.tunDevicesCache
	if cached != nil && (time.Since(cached.at) < tunDeviceListTTL || cached.refreshing) {
		a.mu.Unlock()
		return cached.devices, cached.err
	}
	if cached == nil {
		a.tunDevicesCache = &tunDeviceList{refreshing: true}
	} else {
		cached.refreshing = true
	}
	a.mu.Unlock()
	go a.refreshTunDevices()
	if cached != nil {
		return cached.devices, cached.err
	}
	return nil, nil
}

func (a *App) refreshTunDevices() {
	defer a.recoverBackground("refreshTunDevices")
	devices, err := platform.ListTunDevices()
	a.mu.Lock()
	a.tunDevicesCache = &tunDeviceList{at: time.Now(), devices: devices, err: err}
	a.mu.Unlock()
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	a.updateUI(func() {
		tunDeviceErr.Set(msg)
		tunDeviceRows.Set(devices)
	})
}

func (a *App) invalidateTunDevices() {
	a.mu.Lock()
	a.tunDevicesCache = nil
	a.mu.Unlock()
	go a.refreshTunDevices()
}

// removeTunDevice deletes one device by instance ID, on a worker.
func (a *App) removeTunDevice(instanceID, name string) {
	go func() {
		defer a.recoverBackground("removeTunDevice")
		if err := platform.RemoveTunDeviceByID(instanceID); err != nil {
			a.setError(err)
			return
		}
		a.invalidateTunDevices()
		a.setStatus("已删除网卡：" + name)
	}()
}

// tunDeviceLabel renders one device for the list.
func tunDeviceLabel(d platform.TunDevice, ourName string) string {
	// "Problem" is not shown as a fault: a Wintun device node reports Unknown
	// whenever its driver is not loaded, which is the normal idle state. Calling
	// that "异常" made healthy leftover devices look broken.
	state := "空闲"
	if d.Bound {
		state = "使用中"
	}
	kind := ""
	if ourName != "" && strings.EqualFold(d.Name, ourName) {
		kind = " · 本应用"
	}
	short := d.GUID
	if len(short) > 9 {
		short = short[:9] + "…}"
	}
	return fmt.Sprintf("%s · %s%s · %s", d.Name, state, kind, short)
}

// tunDeviceSection renders the machine-wide Wintun device list.
//
// It exists because "TUN 创建失败" is not actionable on its own: the user needs to
// see which devices are registered, which one is in use, and which leftovers are
// safe to delete. Everything here is read through SetupAPI in-process.
func (a *App) tunDeviceSection() {
	// 首帧只读缓存：枚举在工作线程上跑，回来时发布进 tunDeviceRows，行由信号
	// 驱动，视图不再自己读列表。
	a.tunDevices()
	t := a.theme()

	ui.Column().Style(s.Gap(6), s.Padding(14), s.Radius(t.Radius),
		s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("系统中的 Wintun 虚拟网卡").Style(s.FontSize(a.fs(12)), s.FontWeight(s.Bold), s.TextColor(t.Text))
			ui.Spacer()
			ui.Button("重新枚举").OnClick(func() { a.invalidateTunDevices() })
		})

		ui.Show(func() bool { return tunDeviceErr.Get() != "" }, func() {
			ui.Text(func() string { return "无法枚举虚拟网卡：" + tunDeviceErr.Get() }).
				Style(s.FontSize(a.fs(11)), s.TextColor(t.Danger))
		})

		ui.Show(func() bool { return len(tunDeviceRows.Get()) == 0 && tunDeviceErr.Get() == "" }, func() {
			ui.Text("没有找到虚拟网卡。").Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted))
		})

		ui.For(func() []platform.TunDevice { return tunDeviceRows.Get() }, func(d platform.TunDevice) string { return d.InstanceID }, func(d platform.TunDevice) {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return tunDeviceLabel(d, tunDeviceSig.Peek()) }).
					Style(s.FontSize(a.fs(11)), s.TextColor(t.TextMuted), s.SingleLine(true))
				ui.Spacer()
				ui.Show(func() bool { return !d.Bound }, func() {
					ui.Button("删除").OnClick(func() { a.removeTunDevice(d.InstanceID, d.Name) })
				})
			})
		})
	})
}
