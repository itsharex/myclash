package app

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"myclash/internal/config"
	"myclash/internal/core"
	"myclash/internal/i18n"
	"myclash/internal/platform"
	"myclash/internal/settings"
	"myclash/internal/ui/format"
	"myclash/internal/ui/icons"
	"myclash/internal/ui/widgets"
)

// pageMessages 是本页的错误与状态行：只在有内容时占位，避免空行把页面往下推。
func (a *App) pageMessages(t *ui.Theme) {
	ui.Show(func() bool { return a.us.ErrMsg.Get() != "" }, func() {
		ui.Text(func() string { return a.us.ErrMsg.Get() }).Style(s.TextColor(t.Danger))
	})
	ui.Show(func() bool { return a.us.Status.Get() != "" }, func() {
		ui.Text(func() string { return a.us.Status.Get() }).
			Style(s.TextColor(t.TextMuted), s.FontSize(func() float64 { return float64(a.fs(12)) }))
	})
}

func (a *App) pageOverview() {
	t := a.theme()
	ui.Show(
		func() bool { return a.us.CurrentProfile.Get() == "" },
		func() { a.welcome(t) },
		func() { a.overview(t) },
	)
}

func (a *App) overview(t *ui.Theme) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text("概览").Style(s.FontSize(func() float64 { return float64(a.fsHead(24)) }), s.FontWeight(s.Bold))
		ui.Text("内核状态、实时流量与当前节点").
			Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))
	})

	mode := ui.NewSignal(a.modeIdx)
	ui.Effect(func() {
		if v := mode.Get(); v != a.modeIdx {
			a.modeIdx = v
			a.applyMode(v)
		}
	})
	sysProxy := ui.NewSignal(a.systemProxy)
	ui.Effect(func() {
		if v := sysProxy.Get(); v != a.systemProxy {
			a.systemProxy = v
			a.toggleSystemProxy(v)
		}
	})
	tunOn := ui.NewSignal(a.tunActive())
	tunLast := a.tunActive()
	ui.Effect(func() {
		v := tunOn.Get()
		if v == tunLast {
			return
		}
		tunLast = v
		a.tunEnable = v
		if !v {
			a.cleanupTunAdapterAsync("关闭 TUN")
			a.saveTUN()
			if a.coreReady() {
				a.restartCore()
			}
			return
		}
		a.toggleTUN()
	})

	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Button(func() string {
			if a.us.Started.Get() {
				return "停止内核"
			}
			return "启动内核"
		}).OnClick(func() {
			if a.us.Started.Get() {
				a.stopCore()
				return
			}
			a.startCore()
		})
		ui.Button("重启内核").
			Disabled(func() bool { return !a.us.Started.Get() || a.isBusy() }).
			OnClick(func() { a.restartCore() })
		ui.Segmented(mode, "规则", "全局", "直连")
		ui.Switch(sysProxy, "系统代理")
		ui.Switch(tunOn, "TUN")
	})
	a.pageMessages(t)

	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Text(func() string { return modeLabel(a.us.Mode.Get()) }).
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		ui.Text(func() string {
			if a.tunActive() {
				return "TUN 已启用"
			}
			if a.tunEnable {
				return "TUN 需要管理员权限"
			}
			return "TUN 关闭"
		}).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(func() s.Color {
			if a.tunActive() {
				return t.Success
			}
			if a.tunEnable {
				return t.Danger
			}
			return t.TextMuted
		}))
		ui.Text(func() string {
			if a.systemProxy {
				return "系统代理开"
			}
			return "系统代理关"
		}).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(func() s.Color {
			if a.systemProxy {
				return t.Success
			}
			return t.TextMuted
		}))
		elevation := platform.CurrentElevation()
		switch elevation {
		case platform.ElevationElevated:
			ui.Text("管理员运行").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Success))
		case platform.ElevationAdminNotElevated:
			// The user IS an administrator; saying "普通权限" was wrong and hid
			// the one action that fixes TUN.
			ui.Text("管理员账户 · 未提权").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Danger))
		default:
			ui.Text("普通用户").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		}
		if elevation != platform.ElevationElevated {
			// Without this the user had no way back to TUN after starting the app
			// unelevated (for example from a terminal): the only hint was
			// "run as administrator" in a settings page they had no reason to
			// open. It matters most for the administrator-without-consent case.
			ui.Button("以管理员身份重启").OnClick(func() { a.restartElevated() })
		}
		ui.Show(func() bool { a.us.CurrentProfile.Get(); _, ok := a.profiles.CurrentMeta(); return ok }, func() {
			meta, _ := a.profiles.CurrentMeta()
			ui.Text(func() string { return meta.Name }).
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		})
	})

	ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
		widgets.StatCard(t, "下行", func() string { return format.Rate(a.us.Down.Get()) }, nil, icons.ArrowDown, t.Accent, nil)
		widgets.StatCard(t, "上行", func() string { return format.Rate(a.us.Up.Get()) }, nil, icons.ArrowUp, t.Success, nil)
	})
	ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
		widgets.StatCard(t, "连接", func() string { return fmt.Sprint(len(a.us.Connections.Get())) },
			func() string { return "会话总数" }, icons.Activity, t.Text, nil)
		widgets.StatCard(t, i18n.T("内核", "Core"), func() string { return kernelVersion(a.us.Version.Get()) },
			func() string { return "运行 " + uptime(a.us.StartedAt.Get()) }, icons.Server, t.Text, nil)
	})

	ui.Row().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
		profileCard := widgets.Card(t).Style(s.Grow(2)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("当前配置").Style(s.FontWeight(s.Bold))
				ui.Spacer()
				ui.Button("管理").OnClick(func() { a.router.Push("/profiles") })
			})
			ui.Show(func() bool { a.us.CurrentProfile.Get(); _, ok := a.profiles.CurrentMeta(); return ok }, func() {
				current, _ := a.profiles.CurrentMeta()
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return current.Name }).
						Style(s.FontSize(func() float64 { return float64(a.fs(18)) }), s.FontWeight(s.Bold), s.SingleLine(true))
					ui.Text(func() string { return sourceLabel(current.Source) }).
						Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
				})
				ui.Textf("上次更新 %s", current.UpdatedAt.Format("2006-01-02 15:04")).
					Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
				if u := current.Userinfo; u != nil && u.Total > 0 {
					used := u.Upload + u.Download
					ui.ProgressBar(float64(used)/float64(u.Total)).Style(s.Height(6), s.Width(320))
					ui.Textf("已用 %s / %s", format.Bytes(used), format.Bytes(u.Total)).
						Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					if u.Expire > 0 {
						ui.Textf("到期 %s", time.Unix(u.Expire, 0).Format("2006-01-02")).
							Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					}
				}
			})
		})
		_ = profileCard

		widgets.Card(t).Style(s.Grow(1)).Children(func() {
			// 当前节点跟着代理状态走：Dynamic 订阅信号，变了只重跑这张卡。
			ui.Dynamic(func() {
				group, proxy, ok := a.currentNode(a.us.Proxies.Get(), a.us.Groups.Get())
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("当前节点").Style(s.FontWeight(s.Bold))
					ui.Spacer()
					ui.Button("代理页").OnClick(func() {
						if !ok {
							return
						}
						a.proxyExpanded[group] = true
						a.scrollProxyGroup = group
						a.router.Push("/proxies")
					})
				})
				ui.Show(func() bool { return !ok }, func() {
					ui.Text("内核启动后显示当前节点。").Style(s.TextColor(t.TextMuted))
				})
				ui.Show(func() bool { return ok }, func() {
					ui.Text(func() string { return proxy.Now }).
						Style(s.FontSize(func() float64 { return float64(a.fs(17)) }), s.FontWeight(s.Bold), s.SingleLine(true))
					ui.Textf("%s · %s", group, proxy.Type).
						Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Button("测延迟").OnClick(func() { a.testDelay(proxy.Now) })
					})
				})
			})
		})
	})

	widgets.Card(t).Children(func() {
		results, testing := a.siteSnapshot()
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("连通性").Style(s.FontWeight(s.Bold))
			ui.Text("常用站点可达性").
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
			ui.Spacer()
			ui.Button(func() string {
				if testing {
					return "测试中…"
				}
				return "一键测试"
			}).Disabled(testing).OnClick(func() { a.testSites() })
		})
		ui.Text("经过当前 mixed 端口；generate_204 按 204 校验，其余站点仅 200 才算可达。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		ui.Show(func() bool { return len(results) == 0 }, func() {
			ui.Text("尚未测试。点击「一键测试」检查 Google、YouTube、ChatGPT、GitHub 等站点。").
				Style(s.TextColor(t.TextMuted))
		})
		ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(6)).Children(func() {
			for _, r := range results {
				r := r
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(6, 8), s.Radius(7), s.Background(t.Surface)).Children(func() {
					ui.Text(r.Name).
						Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1))
					if testing {
						ui.Text("…").Style(s.TextColor(t.TextMuted))
					} else if r.OK {
						ui.Textf("%d ms", r.MS).
							Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.FontWeight(s.Bold), s.TextColor(t.Success))
					} else {
						msg := siteShortError(r.Err)
						ui.Text(msg).
							Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Danger), s.SingleLine(true)).
							Tooltip(r.Err)
					}
				})
			}
		})
	})
}

func (a *App) welcome(t *ui.Theme) {
	ui.Column().Style(s.Height(620), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		widgets.Card(t).Style(s.Width(560), s.Padding(32), s.Gap(14)).Children(func() {
			ui.Icon(icons.Layers).Style(s.FontSize(func() float64 { return float64(a.fsHead(44)) }), s.TextColor(t.Accent))
			ui.Text("欢迎使用 myclash").
				Style(s.FontSize(func() float64 { return float64(a.fsHead(26)) }), s.FontWeight(s.Bold))
			ui.Text("一个原生、跨平台的 mihomo 桌面客户端。三步开始：").Style(s.TextColor(t.TextMuted))
			for i, step := range []string{
				"添加订阅或导入本地 mihomo YAML",
				"选中配置，内核自动启动",
				"到「系统代理」开启，开始使用",
			} {
				i, step := i, step
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Textf("%02d", i+1).
						Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.FontWeight(s.Bold), s.TextColor(t.Accent), s.Width(24))
					ui.Text(step).Style(s.TextColor(t.TextMuted))
				})
			}
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Button("添加订阅").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
					OnClick(func() { a.router.Push("/profiles") })
				ui.Button("导入本地 YAML").OnClick(func() { a.importProfile() })
			})
			ui.Text("配置、连接、规则、日志与 DNS 工具都在左侧。").
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		})
	})
}

func sortedGroups(snap core.Snapshot) []string {
	groups := append([]string(nil), snap.Groups...)
	sort.Strings(groups)
	return groups
}

func (a *App) pageProfiles() {
	t := a.theme()
	ui.Show(func() bool { return a.baseUID != "" },
		func() { a.pageProfileEditor() },
		func() { a.profilesBody(t) },
	)
}

func (a *App) profilesBody(t *ui.Theme) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text("配置").Style(s.FontSize(func() float64 { return float64(a.fsHead(24)) }), s.FontWeight(s.Bold))
		ui.Text("订阅与本地 YAML；启用会原子切换内核配置").
			Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))
	})
	a.pageMessages(t)

	subURL := ui.NewSignal(a.subURL)
	ui.Effect(func() { a.subURL = subURL.Get() })
	renameText := ui.NewSignal(a.renameText)
	ui.Effect(func() { a.renameText = renameText.Get() })

	widgets.Card(t).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("添加订阅").Style(s.FontWeight(s.Bold))
			ui.Spacer()
			ui.Button("导入本地 YAML").OnClick(func() { a.importProfile() })
		})
		ui.Form(func() {
			ui.Field("订阅链接", func() {
				ui.TextInput(subURL).Placeholder("https://example.com/sub")
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Button("添加").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
				Disabled(func() bool { return a.isBusy() }).
				OnClick(func() { a.addSubscription() })
		})
	})

	ui.Show(func() bool { a.us.Profiles.Get(); return len(a.profiles.List()) == 0 }, func() {
		ui.Text("还没有配置。添加订阅或导入本地 YAML 后，点「启用」开始代理。").Style(s.TextColor(t.TextMuted))
	})

	ui.For(
		func() []config.Profile { a.us.Profiles.Get(); return a.profiles.List() },
		func(prof config.Profile) string { return prof.UID },
		func(prof config.Profile) {
			widgets.Card(t).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(prof.Name).
						Style(s.FontSize(func() float64 { return float64(a.fs(16)) }), s.FontWeight(s.Bold), s.SingleLine(true))
					ui.Text(sourceLabel(prof.Source)).
						Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					ui.Show(func() bool { return a.us.CurrentProfile.Get() == prof.UID }, func() {
						ui.Text("已启用").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Success))
					})
					// Show that overrides exist: losing them used to be invisible
					// until the next subscription switch.
					if prof.HasOverride {
						ui.Text("YAML 覆写").
							Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					}
					if prof.HasScript {
						ui.Text("脚本").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
					}
					ui.Spacer()
					ui.Button("编辑 YAML").OnClick(func() { a.openProfileEditor(prof.UID) })
					if prof.Source == "subscription" {
						ui.Button("同步").Disabled(func() bool { return a.isBusy() }).
							OnClick(func() { a.syncProfile(prof.UID) })
					}
					ui.Show(func() bool { return a.us.CurrentProfile.Get() != prof.UID }, func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Button("重命名").OnClick(func() { a.beginRename(prof.UID, prof.Name) })
							ui.Button("复制").OnClick(func() { a.duplicateProfile(prof.UID) })
							ui.Button("启用").OnClick(func() { a.selectProfile(prof.UID) })
							ui.Button("删除").OnClick(func() { a.deleteProfile(prof.UID) })
						})
					})
				})
				ui.Show(func() bool { return a.renameUID == prof.UID }, func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Form(func() {
							ui.Field("新名称", func() { ui.TextInput(renameText).Style(s.Width(260)) })
						})
						ui.Button("保存").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
							OnClick(func() { a.saveRename() })
						ui.Button("取消").OnClick(func() { a.renameUID = "" })
					})
				})
				ui.Textf("更新于 %s", prof.UpdatedAt.Format("2006-01-02 15:04")).
					Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
				if u := prof.Userinfo; u != nil && u.Total > 0 {
					used := u.Upload + u.Download
					ui.ProgressBar(float64(used)/float64(u.Total)).Style(s.Height(6), s.Width(360))
					ui.Textf("已用 %s / %s", format.Bytes(used), format.Bytes(u.Total)).
						Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
				}
			})
		},
	)
}

var settingsSectionIDs = []string{"general", "appearance", "kernel", "system", "advanced", "tray", "hotkeys", "update", "data", "about"}

func settingsSectionID(i int) string {
	if i < 0 || i >= len(settingsSectionIDs) {
		return "general"
	}
	return settingsSectionIDs[i]
}

func (a *App) pageSettings() {
	t := a.theme()
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text("设置").Style(s.FontSize(func() float64 { return float64(a.fsHead(24)) }), s.FontWeight(s.Bold))
		ui.Text("外观、内核与系统集成").
			Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))
	})
	a.pageMessages(t)

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Width(176), s.NoShrink(true), s.Gap(2)).Children(func() {
			sections := []struct{ id, label string }{
				{"general", i18n.T("常规", "General")}, {"appearance", i18n.T("外观", "Appearance")}, {"kernel", i18n.T("内核", "Core")},
				{"system", i18n.T("系统", "System")}, {"advanced", i18n.T("高级内核", "Advanced core")}, {"tray", i18n.T("托盘", "Tray")},
				{"hotkeys", i18n.T("热键", "Hotkeys")}, {"update", i18n.T("更新", "Updates")}, {"data", i18n.T("数据", "Data")}, {"about", i18n.T("关于", "About")},
			}
			for i, sec := range sections {
				i, sec := i, sec
				ui.Button(sec.label).Style(
					s.Width(s.Fill), s.Justify(s.Start),
					s.Background(func() s.Color {
						if a.us.SettingsSection.Get() == i {
							return t.Surface
						}
						return s.RGBA(0, 0, 0, 0)
					}),
					s.TextColor(func() s.Color {
						if a.us.SettingsSection.Get() == i {
							return t.Accent
						}
						return t.Text
					}),
				).OnClick(func() { a.us.SettingsSection.Set(i) })
			}
		})
		widgets.Card(t).Style(s.Grow(1)).Children(func() {
			a.settingsForm(t)
		})
	})
}

func (a *App) settingsForm(t *ui.Theme) {
	ui.DynamicOn(func() string { return settingsSectionID(a.us.SettingsSection.Get()) }, func(section string) {
		switch section {
		case "appearance":
			a.settingsAppearance(t)
		case "kernel":
			a.settingsKernel(t)
		case "system":
			a.settingsSystem(t)
		case "general":
			a.settingsGeneral(t)
		case "data":
			a.settingsData(t)
		case "about":
			a.settingsAbout(t)
		case "advanced":
			a.settingsAdvanced(t)
		case "tray":
			a.settingsTray(t)
		case "hotkeys":
			a.settingsHotkeys(t)
		case "update":
			a.settingsUpdate(t)
		}
	})
}

func (a *App) settingsAppearance(t *ui.Theme) {
	ui.Text(i18n.T("外观", "Appearance")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("材质").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	preset := ui.NewSignal(a.presetIdx)
	ui.Effect(func() {
		if v := preset.Get(); v != a.presetIdx {
			a.presetIdx = v
			a.applyAppearance()
		}
	})
	ui.Segmented(preset, "液态玻璃", "透明", "实色")
	ui.Text("液态玻璃模糊窗后内容；透明直接显示桌面；实色关闭透明，适合远程桌面。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	mono := ui.NewSignal(a.monochromeIcons)
	ui.Effect(func() {
		if v := mono.Get(); v != a.monochromeIcons {
			a.monochromeIcons = v
			if err := a.settings.Update(func(st *settings.Settings) { st.UI.MonochromeIcons = v }); err != nil {
				a.setError(err)
			}
			a.invalidate()
		}
	})
	ui.Switch(mono, "侧栏图标使用单色")

	ui.Show(func() bool { return presets[clampIdx(a.presetIdx, len(presets))] != "solid" }, func() {
		opa := ui.NewSignal(a.opacity)
		ui.Effect(func() {
			if v := opa.Get(); v != a.opacity {
				a.opacity = v
				a.applyAppearance()
			}
		})
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("面板不透明度").
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted), s.Width(120))
			ui.Slider(opa, 0, 1).Style(s.Width(260))
			ui.Text(func() string { return fmt.Sprintf("%.0f%%", opa.Get()*100) }).
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted), s.Width(48))
		})
	})

	ui.Text("主题").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	themeIdx := ui.NewSignal(a.themeIdx)
	ui.Effect(func() {
		if v := themeIdx.Get(); v != a.themeIdx {
			a.themeIdx = v
			a.applyTheme(v)
		}
	})
	ui.Segmented(themeIdx, "跟随系统", "浅色", "深色")

	ui.Text("密度").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	density := ui.NewSignal(a.densityIdx)
	ui.Effect(func() {
		if v := density.Get(); v != a.densityIdx {
			a.densityIdx = v
			a.applyAppearance()
		}
	})
	ui.Segmented(density, "舒适", "紧凑")
	ui.Text("舒适：正文 15.5px、行距更松，100% 缩放下就能看清。紧凑：正文 13px、留白更少，一屏能多放几行。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	// Text size and family are separate from the density preset: density
	// changes spacing and the base size, these two change only the glyphs,
	// which is what people actually adjust when 100% display scaling makes
	// the default look small.
	bodySize := ui.NewSignal(a.bodySize)
	ui.Effect(func() {
		if v := bodySize.Get(); v != a.bodySize {
			a.bodySize = v
			a.applyAppearance()
		}
	})
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("正文字号").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted), s.Width(120))
		// Show the resulting body size in pixels: "13 px" is something a
		// person can compare with, "118%" is not.
		ui.StepSlider(bodySize, fontFactorMin, fontFactorMax, 0.05).Style(s.Width(220))
		ui.Text(func() string { return a.bodySizeLabel() }).
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted), s.Width(60))
		ui.Button("默认").OnClick(func() { bodySize.Set(fontFactorDefault) })
	})
	ui.Text("整个界面的文字都跟着这个字号走（标题、正文、表格、侧栏）。窗口放不下时拉大窗口即可。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	ui.Text("字体").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	if a.fontChoices == nil {
		a.loadFontChoices()
	}
	fontOpts := append([]string{"系统默认"}, a.fontChoices...)
	currentFont := a.fontFamily
	if currentFont == "" {
		currentFont = "系统默认"
	}
	font := ui.NewSignal(currentFont)
	ui.Effect(func() {
		v := font.Get()
		if v == "系统默认" {
			v = ""
		}
		if v == a.fontFamily {
			return
		}
		a.fontFamily = v
		a.applyAppearance()
	})
	ui.Select(font, fontOpts).Style(s.Width(260))
	ui.Text("下拉框列出本机全部已安装字体，点选即生效并保存。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
}

func (a *App) settingsKernel(t *ui.Theme) {
	ui.Text(i18n.T("内核", "Core")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("端口、转发模式与日志级别；端口改动会重启内核。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	mixed := ui.NewSignal(a.mixed)
	ui.Effect(func() { a.mixed = mixed.Get() })
	controller := ui.NewSignal(a.controller)
	ui.Effect(func() { a.controller = controller.Get() })

	ui.Form(func() {
		ui.Field("混合端口", func() {
			ui.TextInput(mixed).Style(s.Width(180))
		}).Description("HTTP/SOCKS 客户端连接端口")
		ui.Field("Controller 端口", func() {
			ui.TextInput(controller).Style(s.Width(200))
		}).Description("仅本机 REST，供界面读取状态")
	})
	ui.Text("修改端口会重启内核；端口被占用时会自动回落到随机本机端口。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	ui.Text("转发模式").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	mode := ui.NewSignal(a.modeIdx)
	ui.Effect(func() {
		if v := mode.Get(); v != a.modeIdx {
			a.modeIdx = v
			a.applyMode(v)
		}
	})
	ui.Segmented(mode, "规则", "全局", "直连")

	ui.Text("日志级别").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	level := ui.NewSignal(a.logLevelIdx)
	ui.Effect(func() {
		if v := level.Get(); v != a.logLevelIdx {
			a.logLevelIdx = v
			a.applyLogLevel(v)
		}
	})
	ui.Segmented(level, "Info", "Debug", "Warning", "Error")

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Button("保存").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
			OnClick(func() { a.saveSettings() })
		ui.Button("重启内核").Disabled(func() bool { return !a.us.Started.Get() || a.isBusy() }).
			OnClick(func() { a.restartCore() })
	})
	ui.Text(func() string {
		return fmt.Sprintf("当前内核：%s · %s", kernelVersion(a.us.Version.Get()), startedText(a.us.Started.Get()))
	}).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Button("保存").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
			OnClick(func() { a.saveSettings() })
		ui.Text("修改端口会重启内核。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	})
}

func (a *App) settingsSystem(t *ui.Theme) {
	ui.Text(i18n.T("系统", "System")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("系统代理、绕过列表与连通性测试。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	sysProxy := ui.NewSignal(a.systemProxy)
	ui.Effect(func() {
		if v := sysProxy.Get(); v != a.systemProxy {
			a.systemProxy = v
			a.toggleSystemProxy(v)
		}
	})
	widgets.Card(t).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("系统代理").Style(s.FontSize(func() float64 { return float64(a.fs(14)) }), s.FontWeight(s.Bold))
				ui.Text(func() string {
					return fmt.Sprintf("127.0.0.1:%d", a.us.Settings.Get().Core.MixedPort)
				}).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
			})
			ui.Spacer()
			ui.Switch(sysProxy, "启用")
		})
	})

	ui.Text("绕过列表").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	bypass := ui.NewSignal(a.bypass)
	ui.Effect(func() { a.bypass = bypass.Get() })
	ui.Form(func() {
		ui.Field("绕过列表", func() {
			ui.TextInput(bypass).Style(s.Width(520))
		}).Description("分号分隔，例如 <local>;127.*;192.168.*")
	})
	ui.Button("保存绕过列表").OnClick(func() { a.saveBypass() })

	ui.Text("测试 URL").Style(s.FontSize(func() float64 { return float64(a.fs(13)) }), s.FontWeight(s.Bold))
	ui.Text("测延迟走 HEAD/204 小文件；测速下载下面这个真实文件。留空使用默认值。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	delayURL := ui.NewSignal(a.testDelayURL)
	ui.Effect(func() { a.testDelayURL = delayURL.Get() })
	speedURL := ui.NewSignal(a.testSpeedURL)
	ui.Effect(func() { a.testSpeedURL = speedURL.Get() })
	ui.Form(func() {
		ui.Field("测延迟 URL", func() {
			ui.TextInput(delayURL).Style(s.Width(560))
		}).Description("mihomo 向此 URL 发请求并测量往返时间")
		ui.Field("测速 URL（直链）", func() {
			ui.TextInput(speedURL).Style(s.Width(560))
		}).Description("通过 mixed 端口实际下载该文件计算 Mbps")
	})
	ui.Button("保存测试设置").OnClick(func() {
		d := strings.TrimSpace(a.testDelayURL)
		if d == "" {
			d = "https://www.gstatic.com/generate_204"
		}
		sp := strings.TrimSpace(a.testSpeedURL)
		if sp == "" {
			sp = "https://speed.cloudflare.com/__down?bytes=4000000"
		}
		a.testDelayURL, a.testSpeedURL = d, sp
		if err := a.settings.Update(func(st *settings.Settings) {
			st.Test.DelayURL = d
			st.Test.SpeedURL = sp
		}); err != nil {
			a.setError(err)
			return
		}
		a.setStatus("测试 URL 已保存")
	})
	ui.Text("TUN 需要管理员权限；开启后会自动提权重启。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
}

func (a *App) settingsGeneral(t *ui.Theme) {
	ui.Text(i18n.T("常规", "General")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("启动、关闭与登录时的应用行为。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	ui.Text("语言").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	lang := ui.NewSignal(a.languageIdx)
	ui.Effect(func() {
		v := lang.Get()
		if v == a.languageIdx {
			return
		}
		a.languageIdx = v
		code := "auto"
		if v == 1 {
			code = "zh-CN"
		} else if v == 2 {
			code = "en"
		}
		if err := a.settings.Update(func(st *settings.Settings) { st.App.Language = code }); err != nil {
			a.setError(err)
			return
		}
		i18n.Set(code)
		a.invalidate()
	})
	ui.Segmented(lang, "跟随系统", "简体中文", "English（部分）")

	persist := func() {
		_ = a.settings.Update(func(st *settings.Settings) {
			st.App.AutoStartProfile = a.autoStart
			st.App.CloseToTray = a.closeTray
			st.App.OpenAtLogin = a.openAtLogin
			st.App.Notifications = a.notifications
		})
	}

	autoStart := ui.NewSignal(a.autoStart)
	ui.Effect(func() {
		if v := autoStart.Get(); v != a.autoStart {
			a.autoStart = v
			persist()
		}
	})
	ui.Switch(autoStart, "启动时自动启用上次配置")

	closeTray := ui.NewSignal(a.closeTray)
	ui.Effect(func() {
		if v := closeTray.Get(); v != a.closeTray {
			a.closeTray = v
			persist()
		}
	})
	ui.Switch(closeTray, "关闭窗口时保留在托盘")
	ui.Show(func() bool { return !a.closeTray }, func() {
		ui.Text("关闭窗口将直接退出 myclash（与托盘页同一设置）。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	})

	openAtLogin := ui.NewSignal(a.openAtLogin)
	ui.Effect(func() {
		want := openAtLogin.Get()
		if want == a.openAtLogin {
			return
		}
		a.openAtLogin = want
		// schtasks is slow I/O: keep the switch responsive and apply the
		// change on a worker, rolling both the switch and the saved value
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
				openAtLogin.Set(!want)
				_ = a.settings.Update(func(st *settings.Settings) { st.App.OpenAtLogin = !want })
				a.setError(err)
				a.invalidate()
			})
		}()
		persist()
	})
	ui.Switch(openAtLogin, "登录时启动 myclash（静默驻留托盘）")

	notify := ui.NewSignal(a.notifications)
	ui.Effect(func() {
		if v := notify.Get(); v != a.notifications {
			a.notifications = v
			persist()
		}
	})
	ui.Switch(notify, "窗口不在前台时发送系统通知")
}

func (a *App) settingsData(t *ui.Theme) {
	ui.Text(i18n.T("数据", "Data")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("日志会写到数据目录的 logs/core.log；保留策略只影响这个文件。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	ui.Text("保留时间").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	retention := ui.NewSignal(a.logRetentionIdx)
	ui.Effect(func() { a.logRetentionIdx = retention.Get() })
	ui.Segmented(retention, "永久", "1 天", "7 天", "30 天")

	logMax := ui.NewSignal(a.logMaxText)
	ui.Effect(func() { a.logMaxText = logMax.Get() })
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Form(func() {
			ui.Field("单文件上限 MB", func() {
				ui.TextInput(logMax).Style(s.Width(190))
			}).Description("达到上限时清空当前日志文件（最大 200 MB）")
		})
		ui.Button("应用日志策略").OnClick(func() {
			mb := atoiSafe(a.logMaxText)
			if mb <= 0 {
				mb = 8
			}
			if mb > 1024 {
				mb = 1024
			}
			if err := a.settings.Update(func(st *settings.Settings) {
				st.Logs.Retention = logRetentionValue(a.logRetentionIdx)
				st.Logs.MaxSizeMB = mb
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
		})
		ui.Button("立即清空日志").OnClick(func() {
			a.clearLogs()
			a.setStatus("日志已清空")
		})
	})

	ui.Text("WebDAV 同步").Style(s.FontSize(func() float64 { return float64(a.fs(13)) }), s.FontWeight(s.Bold))
	ui.Text("备份 zip 会 PUT 到该地址；下载后覆盖并重启。密码保存在 settings.yaml，请使用专用应用密码。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	webURL := ui.NewSignal(a.webdavURL)
	ui.Effect(func() { a.webdavURL = webURL.Get() })
	webUser := ui.NewSignal(a.webdavUser)
	ui.Effect(func() { a.webdavUser = webUser.Get() })
	webPass := ui.NewSignal(a.webdavPass)
	ui.Effect(func() { a.webdavPass = webPass.Get() })
	ui.Form(func() {
		ui.Field("WebDAV 地址或文件 URL", func() {
			ui.TextInput(webURL).Style(s.Width(560))
		}).Description("例如 https://dav.example.com/myclash/")
		ui.Field("用户名", func() {
			ui.TextInput(webUser).Style(s.Width(240))
		})
		ui.Field("密码 / 应用密码", func() {
			ui.TextInput(webPass).Style(s.Width(240))
		}).Description("建议使用专用应用密码")
	})
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Button("保存 WebDAV").OnClick(func() { a.saveWebDAV() })
		ui.Button("上传备份").OnClick(func() { a.uploadWebDAV() })
		ui.Button("从 WebDAV 恢复").OnClick(func() { a.downloadWebDAV() })
	})

	ui.Textf("配置目录：%s", a.dataDir).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Text("备份包含设置、订阅、覆写与日志；诊断包不包含订阅原始配置。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Button("打开数据目录").OnClick(func() { a.openDataDir() })
		ui.Button("导出备份").OnClick(func() { a.backupData() })
		ui.Button("导入备份").OnClick(func() { a.restoreData() })
		ui.Button("导出诊断").OnClick(func() { a.exportDiagnostics() })
		ui.Button("重置数据").OnClick(func() { a.resetData() })
		// Only when something is actually wrong: an earlier build could leave
		// the tree unreadable to an unelevated run.
		ui.Show(func() bool { return a.dataDirRepairVisible() }, func() {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Button("修复数据目录权限").OnClick(func() { a.repairDataDirPermissions() })
				ui.Text("当前进程无法完整读取数据目录（可能是旧版本设置的文件权限）。修复需要以管理员身份运行。").
					Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Danger))
			})
		})
	})
}

func (a *App) settingsAbout(t *ui.Theme) {
	ui.Text(i18n.T("关于", "About")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text(func() string {
		return fmt.Sprintf("myclash %s · mihomo %s", mygo.App.Version(), kernelVersion(a.us.Version.Get()))
	}).Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))
	ui.Text("GPL-3.0 · 源码与问题反馈见仓库").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Button("退出 myclash").OnClick(func() { a.quitApp() })
}

func (a *App) settingsAdvanced(t *ui.Theme) {
	ui.Text(i18n.T("高级内核", "Advanced core")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("只在明确知道影响时修改；保存会重启内核。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	unified := ui.NewSignal(a.unifiedDelay)
	ui.Effect(func() { a.unifiedDelay = unified.Get() })
	ui.Switch(unified, "unified-delay（统一延迟）")
	ui.Text("把延迟测试统一成同一种握手方式，数据更可比。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	tcpConcurrent := ui.NewSignal(a.tcpConcurrent)
	ui.Effect(func() { a.tcpConcurrent = tcpConcurrent.Get() })
	ui.Switch(tcpConcurrent, "tcp-concurrent（并发连接）")
	ui.Text("对同一域名同时尝试多个 IP，通常更快，但会增加连接数。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

	ui.Text("find-process-mode（进程归属）").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Text("Off 最省 CPU；Strict 只查询规则需要的连接；Always 每个连接都查询。TUN 开启时会强制 Always，否则进程列无法归属。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	findProcess := ui.NewSignal(a.findProcessIdx)
	ui.Effect(func() { a.findProcessIdx = findProcess.Get() })
	ui.Segmented(findProcess, "Off", "Strict", "Always")

	fingerprint := ui.NewSignal(a.fingerprint)
	ui.Effect(func() { a.fingerprint = fingerprint.Get() })
	iface := ui.NewSignal(a.iface)
	ui.Effect(func() { a.iface = iface.Get() })
	routingMark := ui.NewSignal(a.routingMark)
	ui.Effect(func() { a.routingMark = routingMark.Get() })
	ui.Form(func() {
		ui.Field("TLS 客户端指纹", func() {
			ui.TextInput(fingerprint).Style(s.Width(200))
		}).Description("常用 chrome；匹配服务端指纹策略")
		ui.Field("出站网卡（可选）", func() {
			ui.TextInput(iface).Style(s.Width(200))
		}).Description("留空自动选择；指定时填网卡名")
		ui.Field("routing-mark（Linux）", func() {
			ui.TextInput(routingMark).Style(s.Width(200))
		}).Description("0 表示关闭；需与策略路由配合")
	})
	ui.Text("保存后重启内核生效。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Button("保存").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
			OnClick(func() { a.applyAdvanced() })
		ui.Button("恢复默认").OnClick(func() {
			a.unifiedDelay = true
			a.tcpConcurrent = true
			a.findProcessIdx = findProcessIndex("always")
			a.fingerprint = "chrome"
			a.iface = ""
			a.routingMark = "0"
			unified.Set(true)
			tcpConcurrent.Set(true)
			findProcess.Set(a.findProcessIdx)
			fingerprint.Set("")
			iface.Set("")
			routingMark.Set("0")
			a.applyAdvanced()
		})
		ui.Text("保存后重启内核生效。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	})
}

func (a *App) settingsTray(t *ui.Theme) {
	ui.Text(i18n.T("托盘", "Tray")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Text("关闭窗口后是否继续驻留，以及托盘菜单里能直接做什么。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	// Same setting as the general page's switch; this page does not repeat
	// the control, so the two can never disagree.
	askOnClose := ui.NewSignal(a.askOnClose)
	ui.Effect(func() {
		if v := askOnClose.Get(); v != a.askOnClose {
			a.askOnClose = v
			if err := a.settings.Update(func(st *settings.Settings) { st.App.AskOnClose = v }); err != nil {
				a.setError(err)
			}
		}
	})
	ui.Switch(askOnClose, "关闭窗口时询问（隐藏还是退出）")
	ui.Text("右键托盘图标：显示窗口、当前配置、规则/全局/直连、TUN、重启内核、系统代理、退出。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Text("左键托盘图标：显示主窗口。退出会先移除图标并停止内核。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button("显示窗口").OnClick(func() {
			if a.win == nil {
				return
			}
			a.uiHidden.Store(false)
			a.uiBeat.Store(time.Now().UnixNano())
			a.win.Show()
			a.win.Focus()
		})
		ui.Button("退出 myclash").OnClick(func() { a.quitApp() })
	})
}

func (a *App) settingsHotkeys(t *ui.Theme) {
	ui.Text(i18n.T("热键", "Hotkeys")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	a.mu.Lock()
	hotkeyFailures := append([]string(nil), a.hotkeyFailures...)
	a.mu.Unlock()
	if len(hotkeyFailures) > 0 {
		ui.Text("未生效（被其它程序占用）："+joinNames(hotkeyFailures)+"。改绑或留空即可。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Danger))
	}
	ui.Text("全局热键：窗口不在前台时也会触发。格式如 CmdOrCtrl+Shift+M，留空即禁用。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))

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
	signals := make([]*ui.Signal[string], len(entries))
	seen := map[string]string{}
	conflict := ""
	for i, e := range entries {
		i, e := i, e
		sig := ui.NewSignal(*e.value)
		signals[i] = sig
		ui.Effect(func() {
			v := sig.Get()
			if v == *e.value {
				return
			}
			*e.value = v
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Width(180), s.Gap(2)).Children(func() {
				ui.Text(e.title).Style(s.FontSize(func() float64 { return float64(a.fs(13)) }), s.FontWeight(s.Bold))
				ui.Text(e.desc).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted), s.SingleLine(true))
			})
			ui.TextInput(sig).Style(s.Width(250))
			ui.Button("默认").OnClick(func() { sig.Set(e.def) })
			ui.Button("清除").OnClick(func() { sig.Set("") })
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
		ui.Text("冲突："+conflict).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.Danger))
	}
	ui.Text("保存后立即重新注册；如果组合已被系统或其他应用占用，该项不会生效，可换一个组合。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Button("保存并注册").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).OnClick(func() {
		if conflict != "" {
			a.setError(errors.New(conflict))
			return
		}
		if err := a.settings.Update(func(st *settings.Settings) {
			st.Hotkeys.Show = a.hotkeyShow
			st.Hotkeys.Mode = a.hotkeyMode
			st.Hotkeys.SystemProxy = a.hotkeyProxy
			st.Hotkeys.TUN = a.hotkeyTUN
			st.Hotkeys.Quit = a.hotkeyQuit
		}); err != nil {
			a.setError(err)
			return
		}
		a.registerHotkeys()
		a.setStatus("热键已注册")
	})
}

func (a *App) settingsUpdate(t *ui.Theme) {
	ui.Text(i18n.T("更新", "Updates")).Style(s.FontSize(func() float64 { return float64(a.fs(15)) }), s.FontWeight(s.Bold))
	ui.Textf("当前版本：%s", mygo.App.Version()).Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))

	autoCheck := ui.NewSignal(a.settings.AutoCheckUpdates())
	ui.Effect(func() {
		if v := autoCheck.Get(); v != a.settings.AutoCheckUpdates() {
			if err := a.settings.SetAutoCheckUpdates(v); err != nil {
				a.setError(err)
			}
		}
	})
	ui.Switch(autoCheck, "每天自动检查更新")
	ui.Text("发现新版本时弹出提示；选择“取消”会关闭自动检查。").
		Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	ui.Show(func() bool { return !mygo.Updater.Enabled() }, func() {
		ui.Text("开发版、便携版或未配置签名发布的构建不会自动更新；发布版从 GitHub Releases 检查签名更新。").
			Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	})

	a.mu.Lock()
	status := a.updateStatus
	version := a.updateVersion
	notes := a.updateNotes
	busy := a.updateBusy
	progress := a.updateProgress
	a.mu.Unlock()
	if status != "" {
		ui.Text(status).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
	}
	if progress > 0 && busy {
		ui.ProgressBar(progress).Style(s.Height(6), s.Width(360))
	}
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Button("检查更新").Disabled(busy || !mygo.Updater.Enabled()).OnClick(func() { a.checkUpdates() })
		if version != "" {
			ui.Button("安装并重启").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).
				Disabled(busy).OnClick(func() { a.installUpdate() })
		}
	})
	if notes != "" {
		ui.Text("更新说明").Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
		ui.Text(notes).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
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
	if err := a.settings.Update(func(st *settings.Settings) { st.UI.Theme = mode }); err != nil {
		a.setError(err)
		return
	}
	a.dark = mode == "dark" || (mode == "system" && mygo.Theme.IsDark())
	a.invalidate()
}

func (a *App) pageOverride() {
	t := a.theme()
	current, ok := a.profiles.CurrentMeta()
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text("覆写").Style(s.FontSize(func() float64 { return float64(a.fsHead(24)) }), s.FontWeight(s.Bold))
		ui.Text("YAML 合并：映射深合并、列表前插/后插、delete 点路径；JavaScript：function main(config) 返回新 config").
			Style(s.FontSize(func() float64 { return float64(a.fs(12)) }), s.TextColor(t.TextMuted))
	})
	ui.Show(func() bool { return !ok }, func() {
		ui.Text("先添加并启用一个配置。").Style(s.TextColor(t.TextMuted))
	})
	ui.Show(func() bool { return ok }, func() {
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

		mode := ui.NewSignal(a.overrideMode)
		ui.Effect(func() { a.overrideMode = mode.Get() })
		ui.Segmented(mode, "YAML 合并", "JavaScript")

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Textf("当前配置：%s", current.Name).
				Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
			ui.Text(func() string {
				if a.overrideMode == 1 {
					return "脚本对所有订阅生效；每个订阅的独立脚本会在此基础上继续执行"
				}
				return "YAML 覆写只对当前订阅生效"
			}).Style(s.FontSize(func() float64 { return float64(a.fs(11)) }), s.TextColor(t.TextMuted))
			ui.Spacer()
			ui.Button("保存并重载").Style(s.Background(t.Accent), s.TextColor(t.AccentText)).OnClick(func() {
				if a.overrideMode == 1 {
					a.saveScriptOverride()
					return
				}
				a.saveOverride()
			})
			ui.Button("清空").OnClick(func() {
				if a.overrideMode == 1 {
					a.overrideScript.Buffer.Set("")
					a.saveScriptOverride()
					return
				}
				a.override.Buffer.Set("")
				a.saveOverride()
			})
		})
		a.pageMessages(t)

		ui.Column().Style(
			s.Height(520), s.Background(t.Surface), s.Radius(8), s.Padding(10), s.Overflow(s.Clip),
		).Children(func() {
			view := a.override
			if a.overrideMode == 1 {
				view = a.overrideScript
			}
			editor.View(view).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

func (a *App) currentNode(proxies map[string]core.Proxy, groups []string) (string, core.Proxy, bool) {
	a.mu.Lock()
	group, node := a.proxyGroup, a.proxyNode
	a.mu.Unlock()
	if group != "" {
		if p, ok := proxies[group]; ok {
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
	if p, ok := proxies["GLOBAL"]; ok && realNode(p.Now) {
		return "GLOBAL", p, true
	}
	for _, g := range groups {
		if p, ok := proxies[g]; ok && realNode(p.Now) {
			return g, p, true
		}
	}
	if p, ok := proxies["GLOBAL"]; ok && p.Now != "" {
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

func kernelVersion(ver string) string {
	if v := mihomoVersion(); v != "" {
		return v
	}
	return shortVersion(ver)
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
