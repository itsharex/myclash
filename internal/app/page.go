package app

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"myclash/internal/core"
	"myclash/internal/i18n"
	"myclash/internal/platform"
	"myclash/internal/settings"
	"myclash/internal/ui/acrylic"
	"myclash/internal/ui/format"
	"myclash/internal/ui/icons"
	"myclash/internal/ui/widgets"
)

func (a *App) pageOverview(p acrylic.Palette) {
	s := a.state.View()
	opacity := a.cardOpacity()

	if _, ok := a.profiles.CurrentMeta(); !ok {
		a.welcome(p, opacity)
		return
	}

	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("概览").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("内核状态、实时流量与当前节点").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
		label := "启动内核"
		if s.Started {
			label = "停止内核"
		}
		if acrylic.PrimaryButton(p, label, a.isBusy()).Clicked() {
			if s.Started {
				a.stopCore()
			} else {
				a.startCore()
			}
		}
		if acrylic.Button(p, "重启内核", !s.Started || a.isBusy()).Clicked() {
			a.restartCore()
		}
		if seg := acrylic.SegmentedText(p, &a.modeIdx, "规则", "全局", "直连"); seg.Changed() {
			a.applyMode(a.modeIdx)
		}
		if acrylic.Checkbox(p, &a.systemProxy, "系统代理").Changed() {
			a.toggleSystemProxy(a.systemProxy)
		}
		tunOn := a.tunActive()
		if acrylic.Checkbox(p, &tunOn, "TUN").Changed() {
			a.tunEnable = tunOn
			if !tunOn {
				a.cleanupTunAdapterAsync("关闭 TUN")
				a.saveTUN()
				if a.coreReady() {
					a.restartCore()
				}
			} else {
				a.toggleTUN()
			}
		}
	})
	a.errorBar(p)

	ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
		acrylic.Chip(p, modeLabel(s.Mode), p.InkSubtle)
		if a.tunActive() {
			acrylic.Chip(p, "TUN 已启用", p.Success)
		} else if a.tunEnable {
			acrylic.Chip(p, "TUN 需要管理员权限", p.Danger)
		} else {
			acrylic.Chip(p, "TUN 关闭", p.InkSubtle)
		}
		if a.systemProxy {
			acrylic.Chip(p, "系统代理开", p.Success)
		} else {
			acrylic.Chip(p, "系统代理关", p.InkSubtle)
		}
		elevation := platform.CurrentElevation()
		switch elevation {
		case platform.ElevationElevated:
			acrylic.Chip(p, "管理员运行", p.Success)
		case platform.ElevationAdminNotElevated:
			// The user IS an administrator; saying "普通权限" was wrong and hid
			// the one action that fixes TUN.
			acrylic.Chip(p, "管理员账户 · 未提权", p.Danger)
		default:
			acrylic.Chip(p, "普通用户", p.InkSubtle)
		}
		if elevation != platform.ElevationElevated {
			// Without this the user had no way back to TUN after starting the app
			// unelevated (for example from a terminal): the only hint was
			// "run as administrator" in a settings page they had no reason to
			// open. It matters most for the administrator-without-consent case.
			if acrylic.Button(p, "以管理员身份重启", false).Clicked() {
				a.restartElevated()
			}
		}
		if meta, ok := a.profiles.CurrentMeta(); ok {
			acrylic.Chip(p, meta.Name, p.InkSubtle)
		}
	})

	ui.Row().Style(style.Gap(12), style.Align(style.Stretch)).Children(func() {
		widgets.StatCardFunc(p, opacity, "下行", format.Rate(s.Down),
			"累计 "+format.Bytes(s.TotalDown), icons.ArrowDown, p.Accent,
			len(s.History), func(i int) float64 { return float64(s.History[i].Down) })
		widgets.StatCardFunc(p, opacity, "上行", format.Rate(s.Up),
			"累计 "+format.Bytes(s.TotalUp), icons.ArrowUp, p.Success,
			len(s.History), func(i int) float64 { return float64(s.History[i].Up) })
	})
	ui.Row().Style(style.Gap(12), style.Align(style.Stretch)).Children(func() {
		widgets.StatCard(p, opacity, "连接", fmt.Sprint(len(s.Connections)),
			"会话总数", icons.Activity, p.Ink, nil)
		widgets.StatCard(p, opacity, i18n.T("内核", "Core"), kernelVersion(s.Version),
			"运行 "+uptime(s.StartedAt), icons.Server, p.Ink, nil)
	})

	ui.Row().Style(style.Gap(12), style.Align(style.Stretch)).Children(func() {
		// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		profileCard := a.card(p, opacity).Style(style.Padding(a.cardPad()), style.Grow(2))
		profileCard.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("当前配置").Style(style.FontWeight(style.Bold))
				ui.Spacer()
				if acrylic.Button(p, "管理", false).Clicked() {
					a.router.Push("/profiles")
				}
			})
			current, ok := a.profiles.CurrentMeta()
			if !ok {
				return
			}
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(current.Name).Style(style.FontSize(a.fs(18)), style.FontWeight(style.Bold), style.SingleLine(true))
				acrylic.Chip(p, sourceLabel(current.Source), p.InkSubtle)
			})
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("上次更新 %s", current.UpdatedAt.Format("2006-01-02 15:04")).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if u := current.Userinfo; u != nil && u.Total > 0 {
				used := u.Upload + u.Download
				ui.ProgressBar(float64(used)/float64(u.Total)).Style(style.Height(6), style.Width(320))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("已用 %s / %s", format.Bytes(used), format.Bytes(u.Total)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
				if u.Expire > 0 {
					// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("到期 %s", time.Unix(u.Expire, 0).Format("2006-01-02")).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
				}
			}
		})

		// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		nodeCard := a.card(p, opacity).Style(style.Padding(a.cardPad()), style.Grow(1))
		nodeCard.Children(func() {
			group, proxy, ok := a.currentNode(s)
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("当前节点").Style(style.FontWeight(style.Bold))
				ui.Spacer()
				if acrylic.Button(p, "代理页", false).Clicked() {
					if ok {
						a.proxyExpanded[group] = true
						a.scrollProxyGroup = group
					}
					a.router.Push("/proxies")
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !ok {
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("内核启动后显示当前节点。").Style(style.TextColor(p.InkSubtle))
				return
			}
			// TODO(mygo 1.0): .FontSize(a.fs(17)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(proxy.Now).Style(style.FontSize(a.fs(17)), style.FontWeight(style.Bold), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%s · %s", group, proxy.Type).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			ui.Row().Style(style.Gap(8)).Children(func() {
				if acrylic.Button(p, "测延迟", false).Clicked() {
					a.testDelay(proxy.Now)
				}
			})
		})
	})

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	connectivity := a.panel(p, opacity).Style(style.Padding(a.cardPad()))
	connectivity.Children(func() {
		results, testing := a.siteSnapshot()
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text("连通性").Style(style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("常用站点可达性").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			ui.Spacer()
			label := "一键测试"
			if testing {
				label = "测试中…"
			}
			if acrylic.Button(p, label, testing).Clicked() {
				a.testSites()
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("经过当前 mixed 端口；generate_204 按 204 校验，其余站点仅 200 才算可达。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(results) == 0 {
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("尚未测试。点击「一键测试」检查 Google、YouTube、ChatGPT、GitHub 等站点。").Style(style.TextColor(p.InkMuted))
			return
		}
		ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Gap(6)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, r := range results {
				r := r
				// TODO(mygo 1.0): .Background(p.WashChip) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(6, 8), style.Radius(7), style.Background(p.WashChip)).Children(func() {
					// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(r.Name).Style(style.FontSize(a.fs(12)), style.FontWeight(style.Bold), style.SingleLine(true), style.Grow(1))
					if testing {
						// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("…").Style(style.TextColor(p.InkSubtle))
					} else if r.OK {
						// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(p.Success) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf("%d ms", r.MS).Style(style.FontSize(a.fs(11)), style.FontWeight(style.Bold), style.TextColor(p.Success))
					} else {
						msg := siteShortError(r.Err)
						// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(msg).Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger), style.SingleLine(true)).Tooltip(r.Err)
					}
				})
			}
		})
	})
}

func (a *App) welcome(p acrylic.Palette, opacity float64) {
	ui.Column().Style(style.Height(620), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		card := a.panel(p, opacity).Style(style.Width(560), style.Padding(32), style.Gap(14))
		card.Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fsHead(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icons.Layers).Style(style.FontSize(a.fsHead(44)), style.TextColor(p.Accent))
			// TODO(mygo 1.0): .FontSize(a.fsHead(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("欢迎使用 myclash").Style(style.FontSize(a.fsHead(26)), style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("一个原生、跨平台的 mihomo 桌面客户端。三步开始：").Style(style.TextColor(p.InkMuted))
			for i, step := range []string{
				"添加订阅或导入本地 mihomo YAML",
				"选中配置，内核自动启动",
				"到「系统代理」开启，开始使用",
			} {
				ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(p.Accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%02d", i+1).Style(style.FontSize(a.fs(12)), style.FontWeight(style.Bold), style.TextColor(p.Accent), style.Width(24))
					// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(step).Style(style.TextColor(p.InkMuted))
				})
			}
			ui.Row().Style(style.Gap(10)).Children(func() {
				if acrylic.PrimaryButton(p, "添加订阅", false).Clicked() {
					a.router.Push("/profiles")
				}
				if acrylic.Button(p, "导入本地 YAML", false).Clicked() {
					a.importProfile()
				}
			})
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("配置、连接、规则、日志与 DNS 工具都在左侧。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		})
	})
}

func sortedGroups(s core.Snapshot) []string {
	groups := append([]string(nil), s.Groups...)
	sort.Strings(groups)
	return groups
}
func (a *App) pageProfiles(p acrylic.Palette) {
	if a.baseUID != "" {
		a.pageProfileEditor(p)
		return
	}
	opacity := a.cardOpacity()
	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("配置").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("订阅与本地 YAML；启用会原子切换内核配置").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	form := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()))
	form.Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text("添加订阅").Style(style.FontWeight(style.Bold))
			ui.Spacer()
			if acrylic.Button(p, "导入本地 YAML", false).Clicked() {
				a.importProfile()
			}
		})
		acrylic.TextField(p, &a.subURL, acrylic.TextFieldOptions{
			Placeholder: "https://example.com/sub", Width: 520,
		})
		if acrylic.PrimaryButton(p, "添加", a.isBusy()).Clicked() {
			a.addSubscription()
		}
	})

	list := a.profiles.List()
	selected := a.profiles.Selected()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(list) == 0 {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("还没有配置。添加订阅或导入本地 YAML 后，点「启用」开始代理。").Style(style.TextColor(p.InkMuted))
		return
	}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, prof := range list {
		prof := prof
		current := prof.UID == selected
		// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := a.panel(p, opacity).Style(style.Padding(a.cardPad()))
		card.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(prof.Name).Style(style.FontSize(a.fs(16)), style.FontWeight(style.Bold), style.SingleLine(true))
				acrylic.Chip(p, sourceLabel(prof.Source), p.InkSubtle)
				if current {
					acrylic.Chip(p, "已启用", p.Success)
				}
				// Show that overrides exist: losing them used to be invisible
				// until the next subscription switch.
				if prof.HasOverride {
					acrylic.Chip(p, "YAML 覆写", p.InkSubtle)
				}
				if prof.HasScript {
					acrylic.Chip(p, "脚本", p.InkSubtle)
				}
				ui.Spacer()
				if acrylic.Button(p, "编辑 YAML", false).Clicked() {
					a.openProfileEditor(prof.UID)
				}
				if prof.Source == "subscription" {
					if acrylic.Button(p, "同步", a.isBusy()).Clicked() {
						a.syncProfile(prof.UID)
					}
				}
				if !current {
					if acrylic.Button(p, "重命名", false).Clicked() {
						a.beginRename(prof.UID, prof.Name)
					}
					if acrylic.Button(p, "复制", false).Clicked() {
						a.duplicateProfile(prof.UID)
					}
					if acrylic.Button(p, "启用", false).Clicked() {
						a.selectProfile(prof.UID)
					}
					if acrylic.Button(p, "删除", false).Clicked() {
						a.deleteProfile(prof.UID)
					}
				}
			})
			if a.renameUID == prof.UID {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					acrylic.TextField(p, &a.renameText, acrylic.TextFieldOptions{Width: 260})
					if acrylic.PrimaryButton(p, "保存", false).Clicked() {
						a.saveRename()
					}
					if acrylic.Button(p, "取消", false).Clicked() {
						a.renameUID = ""
					}
				})
			}
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("更新于 %s", prof.UpdatedAt.Format("2006-01-02 15:04")).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			if u := prof.Userinfo; u != nil && u.Total > 0 {
				used := u.Upload + u.Download
				ui.ProgressBar(float64(used)/float64(u.Total)).Style(style.Height(6), style.Width(360))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("已用 %s / %s", format.Bytes(used), format.Bytes(u.Total)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
			}
		})
	}
}
func (a *App) pageSettings(p acrylic.Palette) {
	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("设置").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("外观、内核与系统集成").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	a.errorBar(p)

	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(16), style.Align(style.Stretch)).Children(func() {
		nav := ui.Column().Style(style.Width(176), style.NoShrink(true), style.Gap(2))
		nav.Children(func() {
			sections := []struct{ id, label string }{
				{"general", i18n.T("常规", "General")}, {"appearance", i18n.T("外观", "Appearance")}, {"kernel", i18n.T("内核", "Core")},
				{"system", i18n.T("系统", "System")}, {"advanced", i18n.T("高级内核", "Advanced core")}, {"tray", i18n.T("托盘", "Tray")},
				{"hotkeys", i18n.T("热键", "Hotkeys")}, {"update", i18n.T("更新", "Updates")}, {"data", i18n.T("数据", "Data")}, {"about", i18n.T("关于", "About")},
			}
			for _, s := range sections {
				s := s
				row := acrylic.Row(p, a.settingsSection == s.id)
				row.Children(func() { ui.Text(s.label) })
				if row.Clicked() {
					a.settingsSection = s.id
				}
			}
		})

		// TODO(mygo 1.0): .Padding(a.cardPad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		form := a.panel(p, a.cardOpacity()).Style(style.Padding(a.cardPad()), style.Grow(1))
		form.Children(func() { a.settingsForm(p) })
	})
}

func (a *App) settingsForm(p acrylic.Palette) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch a.settingsSection {
	case "appearance":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("外观", "Appearance")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("材质").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		seg := acrylic.SegmentedText(p, &a.presetIdx, "液态玻璃", "透明", "实色")
		if seg.Changed() {
			a.applyAppearance()
		}
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("液态玻璃模糊窗后内容；透明直接显示桌面；实色关闭透明，适合远程桌面。").
			Style(style.FontSize(11), style.TextColor(p.InkSubtle))
		if acrylic.Checkbox(p, &a.monochromeIcons, "侧栏图标使用单色").Changed() {
			if err := a.settings.Update(func(s *settings.Settings) { s.UI.MonochromeIcons = a.monochromeIcons }); err != nil {
				a.setError(err)
			}
			a.invalidate()
		}
		if presets[clampIdx(a.presetIdx, len(presets))] != "solid" {
			changed := false
			ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("面板不透明度").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle), style.Width(120))
				// TODO(mygo 1.0): ui.Slider takes a signal in 1.0, not a pointer: keep a.opacity in a *ui.Signal and pass it
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if ui.Slider(&a.opacity, 0, 1).Style(style.Width(260)).Changed() {
					changed = true
				}
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%.0f%%", a.opacity*100).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted), style.Width(48))
			})
			if changed {
				a.applyAppearance()
			}
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("主题").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		theme := acrylic.SegmentedText(p, &a.themeIdx, "跟随系统", "浅色", "深色")
		if theme.Changed() {
			a.applyTheme(a.themeIdx)
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("密度").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		density := acrylic.SegmentedText(p, &a.densityIdx, "舒适", "紧凑")
		if density.Changed() {
			a.applyAppearance()
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("舒适：正文 15.5px、行距更松，100% 缩放下就能看清。紧凑：正文 13px、留白更少，一屏能多放几行。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// Text size and family are separate from the density preset: density
		// changes spacing and the base size, these two change only the glyphs,
		// which is what people actually adjust when 100% display scaling makes
		// the default look small.
		fontChanged := false
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("正文字号").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle), style.Width(120))
			// Show the resulting body size in pixels: "13 px" is something a
			// person can compare with, "118%" is not.
			// TODO(mygo 1.0): ui.StepSlider takes a signal in 1.0, not a pointer: keep a.bodySize in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if ui.StepSlider(&a.bodySize, fontFactorMin, fontFactorMax, 0.05).Style(style.Width(220)).Changed() {
				fontChanged = true
			}
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.bodySizeLabel()).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted), style.Width(60))
			if acrylic.Button(p, "默认", false).Clicked() {
				a.bodySize = fontFactorDefault
				fontChanged = true
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("整个界面的文字都跟着这个字号走（标题、正文、表格、侧栏）。窗口放不下时拉大窗口即可。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("字体").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		a.fontPicker(p, func() { fontChanged = true })
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("下拉框列出本机全部已安装字体，点选即生效并保存。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if fontChanged {
			a.applyAppearance()
		}

	case "kernel":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("内核", "Core")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("端口、转发模式与日志级别；端口改动会重启内核。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		ui.Row().Style(style.Gap(12), style.Align(style.Start)).Children(func() {
			acrylic.TextField(p, &a.mixed, acrylic.TextFieldOptions{
				Label: "混合端口", Description: "HTTP/SOCKS 客户端连接端口", Width: 180,
			})
			acrylic.TextField(p, &a.controller, acrylic.TextFieldOptions{
				Label: "Controller 端口", Description: "仅本机 REST，供界面读取状态", Width: 200,
			})
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("修改端口会重启内核；端口被占用时会自动回落到随机本机端口。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("转发模式").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		seg := acrylic.SegmentedText(p, &a.modeIdx, "规则", "全局", "直连")
		if seg.Changed() {
			a.applyMode(a.modeIdx)
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("日志级别").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if lg := acrylic.SegmentedText(p, &a.logLevelIdx, "Info", "Debug", "Warning", "Error"); lg.Changed() {
			a.applyLogLevel(a.logLevelIdx)
		}
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			if acrylic.PrimaryButton(p, "保存", false).Clicked() {
				a.saveSettings()
			}
			if acrylic.Button(p, "重启内核", !a.state.View().Started || a.isBusy()).Clicked() {
				a.restartCore()
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("当前内核：%s · %s", kernelVersion(a.state.View().Version), startedText(a.state.View().Started)).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			if acrylic.PrimaryButton(p, "保存", false).Clicked() {
				a.saveSettings()
			}
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("修改端口会重启内核。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		})

	case "system":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("系统", "System")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Gap(2)).Children(func() {
				// TODO(mygo 1.0): .FontSize(a.fs(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("系统代理").Style(style.FontSize(a.fs(14)), style.FontWeight(style.Bold))
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("127.0.0.1:%d", a.settings.Get().Core.MixedPort).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			})
			ui.Spacer()
			if acrylic.Checkbox(p, &a.systemProxy, "启用").Changed() {
				a.toggleSystemProxy(a.systemProxy)
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("绕过列表").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		acrylic.TextField(p, &a.bypass, acrylic.TextFieldOptions{
			Label: "绕过列表", Description: "分号分隔，例如 <local>;127.*;192.168.*", Width: 520,
		})
		if acrylic.Button(p, "保存绕过列表", false).Clicked() {
			a.saveBypass()
		}
		// TODO(mygo 1.0): .FontSize(a.fs(13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("测试 URL").Style(style.FontSize(a.fs(13)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("测延迟走 HEAD/204 小文件；测速下载下面这个真实文件。留空使用默认值。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		acrylic.TextField(p, &a.testDelayURL, acrylic.TextFieldOptions{
			Label: "测延迟 URL", Description: "mihomo 向此 URL 发请求并测量往返时间", Width: 560,
		})
		acrylic.TextField(p, &a.testSpeedURL, acrylic.TextFieldOptions{
			Label: "测速 URL（直链）", Description: "通过 mixed 端口实际下载该文件计算 Mbps", Width: 560,
		})
		if acrylic.Button(p, "保存测试设置", false).Clicked() {
			delayURL := strings.TrimSpace(a.testDelayURL)
			if delayURL == "" {
				delayURL = "https://www.gstatic.com/generate_204"
			}
			speedURL := strings.TrimSpace(a.testSpeedURL)
			if speedURL == "" {
				speedURL = "https://speed.cloudflare.com/__down?bytes=4000000"
			}
			a.testDelayURL, a.testSpeedURL = delayURL, speedURL
			if err := a.settings.Update(func(s *settings.Settings) {
				s.Test.DelayURL = delayURL
				s.Test.SpeedURL = speedURL
			}); err != nil {
				a.setError(err)
			} else {
				a.setStatus("测试 URL 已保存")
			}
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("TUN 需要管理员权限；开启后会自动提权重启。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))

	case "general":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("常规", "General")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("启动、关闭与登录时的应用行为。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("语言").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if seg := acrylic.SegmentedText(p, &a.languageIdx, "跟随系统", "简体中文", "English（部分）"); seg.Changed() {
			lang := "auto"
			if a.languageIdx == 1 {
				lang = "zh-CN"
			} else if a.languageIdx == 2 {
				lang = "en"
			}
			if err := a.settings.Update(func(st *settings.Settings) { st.App.Language = lang }); err != nil {
				a.setError(err)
			} else {
				i18n.Set(lang)
				a.invalidate()
			}
		}
		changed := false
		if acrylic.Checkbox(p, &a.autoStart, "启动时自动启用上次配置").Changed() {
			changed = true
		}
		if acrylic.Checkbox(p, &a.closeTray, "关闭窗口时保留在托盘").Changed() {
			changed = true
		}
		if !a.closeTray {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("关闭窗口将直接退出 myclash（与托盘页同一设置）。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		}
		if acrylic.Checkbox(p, &a.openAtLogin, "登录时启动 myclash（静默驻留托盘）").Changed() {
			want := a.openAtLogin
			// schtasks is slow I/O: keep the checkbox responsive and apply the
			// change on a worker, rolling both the checkbox and the saved value
			// back if the system refuses it.
			go func() {
				err := a.setOpenAtLogin(want)
				if err == nil {
					return
				}
				a.updateUI(func() {
					if a.openAtLogin != want {
						return
					}
					a.openAtLogin = !want
					_ = a.settings.Update(func(s *settings.Settings) { s.App.OpenAtLogin = !want })
					a.setError(err)
					a.invalidate()
				})
			}()
			changed = true
		}
		if acrylic.Checkbox(p, &a.notifications, "窗口不在前台时发送系统通知").Changed() {
			changed = true
		}
		if changed {
			_ = a.settings.Update(func(s *settings.Settings) {
				s.App.AutoStartProfile = a.autoStart
				s.App.CloseToTray = a.closeTray
				s.App.OpenAtLogin = a.openAtLogin
				s.App.Notifications = a.notifications
			})
		}
	case "data":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("数据", "Data")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("日志会写到数据目录的 logs/core.log；保留策略只影响这个文件。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("保留时间").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		acrylic.SegmentedText(p, &a.logRetentionIdx, "永久", "1 天", "7 天", "30 天")
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			acrylic.TextField(p, &a.logMaxText, acrylic.TextFieldOptions{Label: "单文件上限 MB", Description: "达到上限时清空当前日志文件（最大 200 MB）", Width: 190})
			if acrylic.Button(p, "应用日志策略", false).Clicked() {
				mb := atoiSafe(a.logMaxText)
				if mb <= 0 {
					mb = 8
				}
				if mb > 1024 {
					mb = 1024
				}
				if err := a.settings.Update(func(s *settings.Settings) {
					s.Logs.Retention = logRetentionValue(a.logRetentionIdx)
					s.Logs.MaxSizeMB = mb
				}); err != nil {
					a.setError(err)
					return
				}
				a.mu.Lock()
				a.logMaxMB = mb
				a.logMaxText = strconv.Itoa(mb)
				a.mu.Unlock()
				// Retention may rewrite the file; never do that on the UI thread.
				go a.cleanupLogs()
				a.setStatus("日志策略已应用")
			}
			if acrylic.Button(p, "立即清空日志", false).Clicked() {
				a.clearLogs()
				a.setStatus("日志已清空")
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("WebDAV 同步").Style(style.FontSize(a.fs(13)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("备份 zip 会 PUT 到该地址；下载后覆盖并重启。密码保存在 settings.yaml，请使用专用应用密码。").
			Style(style.FontSize(11), style.TextColor(p.InkSubtle))
		acrylic.TextField(p, &a.webdavURL, acrylic.TextFieldOptions{Label: "WebDAV 地址或文件 URL", Description: "例如 https://dav.example.com/myclash/", Width: 560})
		ui.Row().Style(style.Gap(10)).Children(func() {
			acrylic.TextField(p, &a.webdavUser, acrylic.TextFieldOptions{Label: "用户名", Width: 240})
			acrylic.TextField(p, &a.webdavPass, acrylic.TextFieldOptions{Label: "密码 / 应用密码", Description: "建议使用专用应用密码", Width: 240})
		})
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			if acrylic.Button(p, "保存 WebDAV", false).Clicked() {
				a.saveWebDAV()
			}
			if acrylic.Button(p, "上传备份", false).Clicked() {
				a.uploadWebDAV()
			}
			if acrylic.Button(p, "从 WebDAV 恢复", false).Clicked() {
				a.downloadWebDAV()
			}
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("配置目录：%s", a.dataDir).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("备份包含设置、订阅、覆写与日志；诊断包不包含订阅原始配置。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			if acrylic.Button(p, "打开数据目录", false).Clicked() {
				a.openDataDir()
			}
			if acrylic.Button(p, "导出备份", false).Clicked() {
				a.backupData()
			}
			if acrylic.Button(p, "导入备份", false).Clicked() {
				a.restoreData()
			}
			if acrylic.Button(p, "导出诊断", false).Clicked() {
				a.exportDiagnostics()
			}
			if acrylic.Button(p, "重置数据", false).Clicked() {
				a.resetData()
			}
			// Only when something is actually wrong: an earlier build could leave
			// the tree unreadable to an unelevated run.
			if a.dataDirRepairVisible() {
				if acrylic.Button(p, "修复数据目录权限", false).Clicked() {
					a.repairDataDirPermissions()
				}
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("当前进程无法完整读取数据目录（可能是旧版本设置的文件权限）。修复需要以管理员身份运行。").Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger))
			}
		})

	case "about":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("关于", "About")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("myclash %s · mihomo %s", mygo.App.Version(), kernelVersion(a.state.View().Version)).Style(style.FontSize(a.fs(12)), style.TextColor(p.InkMuted))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("GPL-3.0 · 源码与问题反馈见仓库").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if acrylic.Button(p, "退出 myclash", false).Clicked() {
			a.quitApp()
		}

	case "advanced":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("高级内核", "Advanced core")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("只在明确知道影响时修改；保存会重启内核。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		changed := false
		if acrylic.Checkbox(p, &a.unifiedDelay, "unified-delay（统一延迟）").Changed() {
			changed = true
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("把延迟测试统一成同一种握手方式，数据更可比。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if acrylic.Checkbox(p, &a.tcpConcurrent, "tcp-concurrent（并发连接）").Changed() {
			changed = true
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("对同一域名同时尝试多个 IP，通常更快，但会增加连接数。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("find-process-mode（进程归属）").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("Off 最省 CPU；Strict 只查询规则需要的连接；Always 每个连接都查询。TUN 开启时会强制 Always，否则进程列无法归属。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		fp := acrylic.SegmentedText(p, &a.findProcessIdx, "Off", "Strict", "Always")
		if fp.Changed() {
			changed = true
		}
		ui.Row().Style(style.Gap(12), style.Align(style.Start)).Children(func() {
			acrylic.TextField(p, &a.fingerprint, acrylic.TextFieldOptions{
				Label: "TLS 客户端指纹", Description: "常用 chrome；匹配服务端指纹策略", Width: 200,
			})
			acrylic.TextField(p, &a.iface, acrylic.TextFieldOptions{
				Label: "出站网卡（可选）", Description: "留空自动选择；指定时填网卡名", Width: 200,
			})
			acrylic.TextField(p, &a.routingMark, acrylic.TextFieldOptions{
				Label: "routing-mark（Linux）", Description: "0 表示关闭；需与策略路由配合", Width: 200,
			})
		})
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("保存后重启内核生效。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			if acrylic.PrimaryButton(p, "保存", false).Clicked() {
				changed = true
			}
			if acrylic.Button(p, "恢复默认", false).Clicked() {
				a.unifiedDelay = true
				a.tcpConcurrent = true
				a.findProcessIdx = findProcessIndex("always")
				a.fingerprint = "chrome"
				a.iface = ""
				a.routingMark = "0"
				changed = true
			}
			if changed {
				// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("保存后重启内核生效。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			}
		})
		if changed {
			a.applyAdvanced()
		}
	case "tray":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("托盘", "Tray")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("关闭窗口后是否继续驻留，以及托盘菜单里能直接做什么。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// Same setting as the general page's checkbox; this page does not repeat
		// the control, so the two can never disagree.
		if acrylic.Checkbox(p, &a.askOnClose, "关闭窗口时询问（隐藏还是退出）").Changed() {
			if err := a.settings.Update(func(s *settings.Settings) { s.App.AskOnClose = a.askOnClose }); err != nil {
				a.setError(err)
			}
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("右键托盘图标：显示窗口、当前配置、规则/全局/直连、TUN、重启内核、系统代理、退出。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("左键托盘图标：显示主窗口。退出会先移除图标并停止内核。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		ui.Row().Style(style.Gap(8)).Children(func() {
			if acrylic.Button(p, "显示窗口", false).Clicked() && a.win != nil {
				a.uiHidden.Store(false)
				a.uiBeat.Store(time.Now().UnixNano())
				a.win.Show()
				a.win.Focus()
			}
			if acrylic.Button(p, "退出 myclash", false).Clicked() {
				a.quitApp()
			}
		})

	case "hotkeys":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("热键", "Hotkeys")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		a.mu.Lock()
		hotkeyFailures := append([]string(nil), a.hotkeyFailures...)
		a.mu.Unlock()
		if len(hotkeyFailures) > 0 {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("未生效（被其它程序占用）："+joinNames(hotkeyFailures)+"。改绑或留空即可。").Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger))
		}
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("全局热键：窗口不在前台时也会触发。格式如 CmdOrCtrl+Shift+M，留空即禁用。").
			Style(style.FontSize(11), style.TextColor(p.InkSubtle))
		type hotkeyEntry struct {
			title string
			desc  string
			value *string
			def   string
		}
		entries := []hotkeyEntry{
			{"显示窗口", "唤醒并聚焦主窗口", &a.hotkeyShow, "CmdOrCtrl+Shift+M"},
			{"切换模式", "规则 → 全局 → 直连 循环", &a.hotkeyMode, "CmdOrCtrl+Shift+R"},
			{"系统代理", "打开或关闭系统代理", &a.hotkeyProxy, "CmdOrCtrl+Shift+P"},
			{"TUN", "打开或关闭 TUN", &a.hotkeyTUN, "CmdOrCtrl+Shift+T"},
			{"退出应用", "立即退出并释放内核", &a.hotkeyQuit, "CmdOrCtrl+Shift+Q"},
		}
		seen := map[string]string{}
		conflict := ""
		for _, e := range entries {
			e := e
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Column().Style(style.Width(180), style.Gap(2)).Children(func() {
					// TODO(mygo 1.0): .FontSize(a.fs(13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(e.title).Style(style.FontSize(a.fs(13)), style.FontWeight(style.Bold))
					// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(e.desc).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle), style.SingleLine(true))
				})
				acrylic.TextField(p, e.value, acrylic.TextFieldOptions{Width: 250})
				if acrylic.Button(p, "默认", false).Clicked() {
					*e.value = e.def
				}
				if acrylic.Button(p, "清除", false).Clicked() {
					*e.value = ""
				}
			})
			v := strings.ToLower(strings.TrimSpace(*e.value))
			if v == "" {
				continue
			}
			if prev, ok := seen[v]; ok {
				conflict = fmt.Sprintf("%s 与 %s 使用了同一个组合：%s", prev, e.title, *e.value)
			} else {
				seen[v] = e.title
			}
		}
		if conflict != "" {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.Danger) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("冲突："+conflict).Style(style.FontSize(a.fs(11)), style.TextColor(p.Danger))
		}
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("保存后立即重新注册；如果组合已被系统或其他应用占用，该项不会生效，可换一个组合。").
			Style(style.FontSize(11), style.TextColor(p.InkSubtle))
		if acrylic.PrimaryButton(p, "保存并注册", false).Clicked() {
			if conflict != "" {
				a.setError(errors.New(conflict))
				return
			}
			if err := a.settings.Update(func(s *settings.Settings) {
				s.Hotkeys.Show = a.hotkeyShow
				s.Hotkeys.SystemProxy = a.hotkeyProxy
				s.Hotkeys.TUN = a.hotkeyTUN
				s.Hotkeys.Mode = a.hotkeyMode
				s.Hotkeys.Quit = a.hotkeyQuit
			}); err != nil {
				a.setError(err)
				return
			}
			a.registerHotkeys()
			a.setStatus("热键已注册")
		}

	case "update":
		// TODO(mygo 1.0): .FontSize(a.fs(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(i18n.T("更新", "Updates")).Style(style.FontSize(a.fs(15)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("当前版本：%s", mygo.App.Version()).Style(style.FontSize(a.fs(12)), style.TextColor(p.InkMuted))
		autoCheck := a.settings.AutoCheckUpdates()
		if acrylic.Checkbox(p, &autoCheck, "每天自动检查更新").Changed() {
			if err := a.settings.SetAutoCheckUpdates(autoCheck); err != nil {
				a.setError(err)
			}
		}
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("发现新版本时弹出提示；选择“取消”会关闭自动检查。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		if !mygo.Updater.Enabled() {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("开发版、便携版或未配置签名发布的构建不会自动更新；发布版从 GitHub Releases 检查签名更新。").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		}
		a.mu.Lock()
		status := a.updateStatus
		version := a.updateVersion
		notes := a.updateNotes
		busy := a.updateBusy
		progress := a.updateProgress
		a.mu.Unlock()
		if status != "" {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(status).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		}
		if progress > 0 && busy {
			ui.ProgressBar(progress).Style(style.Height(6), style.Width(360))
		}
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			if acrylic.Button(p, "检查更新", busy || !mygo.Updater.Enabled()).Clicked() {
				a.checkUpdates()
			}
			if version != "" && acrylic.PrimaryButton(p, "安装并重启", busy).Clicked() {
				a.installUpdate()
			}
		})
		if notes != "" {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("更新说明").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(notes).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkMuted))
		}
	}
}
func (a *App) isBusy() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.busy
}

func (a *App) applyTheme(idx int) {
	modes := []string{"system", "light", "dark"}
	if idx < 0 || idx >= len(modes) {
		return
	}
	mode := modes[idx]
	if err := a.settings.Update(func(s *settings.Settings) { s.UI.Theme = mode }); err != nil {
		a.setError(err)
		return
	}
	acrylic.SetAppearance(mode)
	a.dark = mode == "dark" || (mode == "system" && mygo.Theme.IsDark())
	a.invalidate()
}

func (a *App) pageOverride(p acrylic.Palette) {
	current, ok := a.profiles.CurrentMeta()
	ui.Column().Style(style.Gap(2)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fsHead(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("覆写").Style(style.FontSize(a.fsHead(24)), style.FontWeight(style.Bold))
		// TODO(mygo 1.0): .FontSize(a.fs(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("YAML 合并：映射深合并、列表前插/后插、delete 点路径；JavaScript：function main(config) 返回新 config").Style(style.FontSize(a.fs(12)), style.TextColor(p.InkSubtle))
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !ok {
		// TODO(mygo 1.0): .TextColor(p.InkMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("先添加并启用一个配置。").Style(style.TextColor(p.InkMuted))
		return
	}
	if a.override == nil || a.overrideUID != current.UID {
		data, _ := a.profiles.Override(current.UID)
		buf := editor.NewBuffer(string(data))
		buf.SetLanguage(editor.LanguageFor("override.yaml"))
		a.override = &editor.State{Buffer: buf}
		a.overrideUID = current.UID
	}
	// The script is a single global document. It used to be keyed by the
	// profile UID, so switching subscriptions silently "lost" it; the global
	// script applies to every profile and survives those switches.
	if a.overrideScript == nil {
		data, _ := a.profiles.ScriptGlobal()
		buf := editor.NewBuffer(string(data))
		buf.SetLanguage(editor.LanguageFor("override.js"))
		a.overrideScript = &editor.State{Buffer: buf}
		a.overrideScriptUID = "global"
	}
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		acrylic.SegmentedText(p, &a.overrideMode, "YAML 合并", "JavaScript")
	})
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("当前配置：%s", current.Name).Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.overrideMode == 1 {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("脚本对所有订阅生效；每个订阅的独立脚本会在此基础上继续执行").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		} else {
			// TODO(mygo 1.0): .FontSize(a.fs(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(p.InkSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("YAML 覆写只对当前订阅生效").Style(style.FontSize(a.fs(11)), style.TextColor(p.InkSubtle))
		}
		ui.Spacer()
		if acrylic.PrimaryButton(p, "保存并重载", false).Clicked() {
			if a.overrideMode == 1 {
				a.saveScriptOverride()
			} else {
				a.saveOverride()
			}
		}
		if acrylic.Button(p, "清空", false).Clicked() {
			if a.overrideMode == 1 {
				a.overrideScript.Buffer.Set("")
				a.saveScriptOverride()
			} else {
				a.override.Buffer.Set("")
				a.saveOverride()
			}
		}
	})
	a.errorBar(p)
	// TODO(mygo 1.0): .Background(p.Code) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Height(520), style.Background(p.Code), style.Radius(8), style.Padding(10), style.Overflow(style.Clip)).Children(func() {
		view := a.override
		if a.overrideMode == 1 {
			view = a.overrideScript
		}
		editor.View(view).Fill()
	})
}

func (a *App) currentNode(s core.Snapshot) (string, core.Proxy, bool) {
	a.mu.Lock()
	group, node := a.proxyGroup, a.proxyNode
	a.mu.Unlock()
	if group != "" {
		if p, ok := s.Proxies[group]; ok {
			if node == "" || node == p.Now {
				if p.Now != "" {
					return group, p, true
				}
			} else {
				for _, member := range p.All {
					if member == node {
						p.Now = node
						return group, p, true
					}
				}
			}
		}
	}
	if p, ok := s.Proxies["GLOBAL"]; ok && realNode(p.Now) {
		return "GLOBAL", p, true
	}
	for _, g := range s.Groups {
		if p, ok := s.Proxies[g]; ok && realNode(p.Now) {
			return g, p, true
		}
	}
	if p, ok := s.Proxies["GLOBAL"]; ok && p.Now != "" {
		return "GLOBAL", p, true
	}
	return "", core.Proxy{}, false
}

func realNode(name string) bool {
	switch name {
	case "", "DIRECT", "REJECT", "REJECT-DROP", "PASS":
		return false
	}
	return true
}
func kernelVersion(core string) string {
	if v := mihomoVersion(); v != "" {
		return v
	}
	return shortVersion(core)
}

func shortVersion(v string) string {
	if v == "" {
		return "未运行"
	}
	if len(v) > 12 {
		return v[:12]
	}
	return v
}

func uptime(start time.Time) string {
	if start.IsZero() {
		return "—"
	}
	return time.Since(start).Round(time.Second).String()
}

func sourceLabel(source string) string {
	if source == "subscription" {
		return "订阅"
	}
	return "本地"
}
