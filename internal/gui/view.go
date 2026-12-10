package gui

import (
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

func (m *model) view(c *ui.Context) {
	m.flatten()
	t := c.Theme()
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		m.header(c, t)
		ui.Split(c, &m.splitX, func() {
			m.sidebar(c, t)
		}, func() {
			ui.SplitVertical(c, &m.splitY, func() {
				m.treePanel(c, t)
			}, func() {
				m.detail(c, t)
			})
		}).Fill()
	})
}

func (m *model) header(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, 16).Gap(10).AlignItems(ui.Center).
		Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		Children(func() {
			ui.Text(c, "acdesktop").FontSize(15).Bold().TextColor(t.Text)
			ui.Text(c, "无障碍树浏览器").FontSize(11).TextColor(t.TextMuted)
			ui.Box(c).Grow(1)
			ui.SearchField(c, &m.query).Width(240).Placeholder("搜索 role / 名称 / id")
			ui.Segmented(c, &m.mode, "全部", "可交互")
			if ui.Button(c, "刷新窗口").Clicked() {
				m.reloadWindows()
			}
			if ui.PrimaryButton(c, "读取当前窗口").Clicked() {
				m.observe()
			}
		})
}

func (m *model) sidebar(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Background(t.Surface).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).
		Children(func() {
			ui.Row(c).Padding(12, 12).Children(func() {
				ui.Text(c, "窗口").FontSize(11).Bold().TextColor(t.TextMuted)
			})
			ui.Scroll(c).Fill().Children(func() {
				for i := range m.windows {
					index := i
					win := m.windows[i]
					row := ui.Column(c).Padding(7, 12).Gap(2)
					if index == m.selectedWindow {
						row.Background(t.Selection)
					}
					row.OnClick(func() {
						m.selectedWindow = index
						m.observe()
					})
					row.Children(func() {
						ui.Text(c, win.App).FontSize(12).Bold().TextColor(t.Text)
						title := truncate(win.Title, 30)
						if title == "" {
							title = "(无标题)"
						}
						ui.Text(c, title).FontSize(11).TextColor(t.TextMuted)
					})
				}
			})
		})
}

func (m *model) treePanel(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).PaddingX(14).PaddingY(9).Gap(10).AlignItems(ui.Center).Children(func() {
			title := "未选择窗口"
			if win := m.currentWindow(); win != nil {
				title = win.Title
				if win.App != "" {
					title = win.App + "  ·  " + win.Title
				}
			}
			ui.Text(c, truncate(title, 64)).FontSize(12).Bold().TextColor(t.Text).Grow(1)
			ui.Text(c, m.status).FontSize(11).TextColor(t.TextMuted)
			if ui.Button(c, "展开全部").Clicked() {
				m.expandAll()
			}
			if ui.Button(c, "折叠").Clicked() {
				m.collapseAll()
			}
		})
		ui.Divider(c)
		if len(m.rows) == 0 {
			ui.Column(c).Fill().Center().Padding(24).Gap(6).Children(func() {
				if m.root == nil {
					ui.Text(c, "左侧选择一个窗口，顶部“读取当前窗口”重新抓取").TextColor(t.TextMuted).FontSize(12)
					return
				}
				ui.Text(c, "这个窗口没有暴露无障碍子树").TextColor(t.Text).FontSize(13).Bold()
				ui.Text(c, "换成“全部”视图，或换一个窗口再试").TextColor(t.TextMuted).FontSize(11)
			})
			return
		}
		ui.List(c, m.treeList, len(m.rows), func(i int) {
			m.treeRow(c, t, i)
		}).Fill()
	})
}

func (m *model) treeRow(c *ui.Context, t *ui.Theme, i int) {
	row := m.rows[i]
	node := row.node
	ui.Row(c).Gap(7).PaddingX(8 + float32(row.depth)*15).AlignItems(ui.Center).Children(func() {
		if row.hasChildren {
			glyph := "▸"
			if row.open {
				glyph = "▾"
			}
			arrow := ui.Text(c, glyph).FontSize(11).TextColor(t.TextMuted).Width(12)
			arrow.OnClick(func() {
				m.expanded[node] = !m.expanded[node]
				c.Invalidate()
			})
		} else {
			ui.Box(c).Width(12)
		}
		ui.Text(c, node.Role).FontSize(10).Bold().TextColor(roleColor(t, node.Role)).Width(84)
		label := tree.Label(node)
		text := ui.Text(c, truncate(label, 72)).FontSize(12).TextColor(t.Text).Grow(1)
		if node.Bounds != nil {
			text.Tooltip(label)
		}
		if node.Value != "" {
			ui.Text(c, truncate(node.Value, 24)).FontSize(11).TextColor(t.TextMuted).Width(150)
		}
		if node.Ref != "" {
			ui.Text(c, node.Ref).FontSize(10).TextColor(t.TextMuted)
		}
	})
}

func (m *model) detail(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Background(t.Surface).Padding(14).Gap(7).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).
		Children(func() {
			node := m.selectedNode()
			if node == nil {
				ui.Text(c, "未选择节点").FontSize(12).TextColor(t.TextMuted)
				return
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, truncate(tree.Label(node), 70)).FontSize(14).Bold().TextColor(t.Text).Grow(1)
				ui.Badge(c, node.Role)
			})
			ui.Row(c).Gap(18).Children(func() {
				ui.Textf(c, "ref  %s", node.Ref).FontSize(11).TextColor(t.TextMuted)
				if node.NativeID != "" {
					ui.Textf(c, "native_id  %s", node.NativeID).FontSize(11).TextColor(t.TextMuted)
				}
				if node.Bounds != nil {
					ui.Textf(c, "box  %d, %d · %d × %d", node.Bounds.X, node.Bounds.Y, node.Bounds.Width, node.Bounds.Height).
						FontSize(11).TextColor(t.TextMuted)
				}
			})
			if node.Value != "" {
				ui.Textf(c, "value  %s", truncate(node.Value, 120)).FontSize(11).TextColor(t.TextMuted)
			}
			ui.Row(c).Gap(8).Children(func() {
				if ui.PrimaryButton(c, "点击").Clicked() {
					m.perform(platform.ActionClick)
				}
				if ui.Button(c, "切换").Clicked() {
					m.perform(platform.ActionToggle)
				}
				if ui.Button(c, "选择").Clicked() {
					m.perform(platform.ActionSelect)
				}
				if ui.Button(c, "聚焦").Clicked() {
					m.perform(platform.ActionFocus)
				}
				if ui.Button(c, "复制 ref").Clicked() && node.Ref != "" {
					c.WriteClipboard(node.Ref)
					c.Toast("已复制 " + node.Ref)
				}
			})
		})
}

func roleColor(t *ui.Theme, role string) ui.Color {
	switch role {
	case "button", "splitbutton", "hyperlink":
		return t.Accent
	case "edit", "document", "combobox":
		return t.Warning
	case "checkbox", "radiobutton", "toggle", "slider":
		return t.Success
	case "menuitem", "tabitem", "treeitem", "listitem":
		return t.Text
	}
	return t.TextMuted
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
