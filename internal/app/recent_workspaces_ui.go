package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/recent"
	"github.com/helloxz/zpad/internal/theme"
	"github.com/helloxz/zpad/locales"
)

// recentWorkspacesModal draws the centered switcher for recently opened
// workspaces. DialogBase closes it on Escape and on a backdrop click.
func (a *App) recentWorkspacesModal(c *ui.Context, t *ui.Theme) {
	if !a.recentWorkspacesOpen {
		return
	}
	width, height := c.Size()
	panelW := min(float32(560), width-40)
	if panelW < 280 {
		panelW = max(width-24, 240)
	}
	panelH := min(float32(460), height*0.72)
	if panelH < 220 {
		panelH = max(height-80, 200)
	}
	ui.DialogBase(c, &a.recentWorkspacesOpen, func(backdrop, panel ui.Element) {
		c.SetTheme(t)
		backdrop.Background(ui.RGBA(0, 0, 0, 0.35))
		panel.Width(panelW).Height(panelH).Padding(14).Gap(10).
			Background(t.Background).Border(1, t.Border).Radius(14).
			Shadow(0, 16, 48, 0, ui.RGBA(0, 0, 0, 0.28))
		downPanel := panel.Shortcut(0, ui.KeyDown)
		downOverlay := backdrop.OverlayShortcut(0, ui.KeyDown)
		upPanel := panel.Shortcut(0, ui.KeyUp)
		upOverlay := backdrop.OverlayShortcut(0, ui.KeyUp)
		enterOverlay := backdrop.OverlayShortcut(0, ui.KeyEnter)
		if downPanel || downOverlay {
			a.moveRecentWorkspaceSelection(1)
		}
		if upPanel || upOverlay {
			a.moveRecentWorkspaceSelection(-1)
		}
		if enterOverlay {
			a.openSelectedRecentWorkspace()
		}
		panel.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, locales.OpenRecentWorkspaces()).FontSize(14).Bold()
				ui.Spacer(c)
				if ui.Button(c, locales.OpenFolder()).Cursor(ui.CursorPointer).Clicked() {
					a.closeRecentWorkspaces()
					a.OpenFolderDialog()
				}
			})
			a.recentWorkspacesSearchField(c, t)
			a.recentWorkspacesBody(c, t)
			a.recentWorkspacesFooter(c, t)
		})
	})
	if !a.recentWorkspacesOpen {
		a.resetRecentWorkspacesView()
	}
}

func (a *App) recentWorkspacesSearchField(c *ui.Context, t *ui.Theme) {
	field := ui.Row(c).Height(32).FillWidth().AlignItems(ui.Center).Gap(6).
		Padding(0, 10).Radius(6).Background(t.Surface).Border(1, t.Border)
	var in ui.Element
	field.Children(func() {
		ui.Icon(c, iconSearch).FontSize(14).TextColor(t.TextMuted).Shrink(0)
		in = ui.TextInputBase(c, &a.recentWorkspacesQuery).Grow(1).AutoFocus().
			Label(locales.RecentWorkspacesSearchLabel()).
			Placeholder(locales.RecentWorkspacesSearchLabel())
		if a.recentWorkspacesFocus {
			in.Focus()
			a.recentWorkspacesFocus = false
		}
		if in.Changed() {
			a.refreshRecentWorkspaceRows()
			a.update()
		}
		if in.Submitted() {
			a.openSelectedRecentWorkspace()
		}
		if a.recentWorkspacesQuery != "" {
			b := ui.ButtonBase(c).Size(18, 18).Center().Radius(9).
				Label(locales.SearchClear()).Cursor(ui.CursorPointer).KeepFocus()
			if b.Hovered() {
				b.Background(t.SurfaceHover)
			}
			b.Children(func() {
				ui.Icon(c, iconClose).FontSize(12).TextColor(t.TextMuted)
			})
			if b.Clicked() {
				a.recentWorkspacesQuery = ""
				a.recentWorkspacesFocus = true
				a.refreshRecentWorkspaceRows()
				a.update()
			}
			tooltipBelow(c, t, b, locales.SearchClear())
		}
	})
	if in.FocusWithin() {
		field.BorderColor(t.Focus)
	}
	if field.Clicked() {
		in.Focus()
	}
}

func (a *App) recentWorkspacesBody(c *ui.Context, t *ui.Theme) {
	if len(a.recentWorkspacesRows) == 0 {
		msg := locales.RecentWorkspacesEmpty()
		if a.recentWorkspacesQuery != "" {
			msg = locales.RecentWorkspacesNoMatch()
		}
		ui.Column(c).Grow(1).Center().Gap(10).Padding(16).Children(func() {
			ui.Text(c, msg).FontSize(12).TextColor(t.TextMuted).SingleLine()
			if a.recentWorkspacesQuery == "" {
				if ui.PrimaryButton(c, locales.OpenFolder()).Cursor(ui.CursorPointer).Clicked() {
					a.closeRecentWorkspaces()
					a.OpenFolderDialog()
				}
			}
		})
		return
	}

	a.recentWorkspacesList.Selected = &a.recentWorkspacesSel
	a.recentWorkspacesList.KeepAccent = true
	a.recentWorkspacesList.Label = func(i int) string {
		if i < 0 || i >= len(a.recentWorkspacesRows) {
			return ""
		}
		return workspaceDisplayName(a.recentWorkspacesRows[i])
	}
	a.recentWorkspacesList.Key = func(i int) any {
		if i < 0 || i >= len(a.recentWorkspacesRows) {
			return i
		}
		return a.recentWorkspacesRows[i]
	}
	var list ui.Element
	ui.Themed(c, theme.ResultList(t)).Grow(1).Background(ui.Transparent).Children(func() {
		list = ui.List(c, &a.recentWorkspacesList, len(a.recentWorkspacesRows), func(i int) {
			if i < 0 || i >= len(a.recentWorkspacesRows) {
				return
			}
			a.recentWorkspaceRow(c, t, a.recentWorkspacesRows[i])
		}).Grow(1)
	})
	if list.Submitted() {
		a.openSelectedRecentWorkspace()
	}
}

func (a *App) recentWorkspaceRow(c *ui.Context, t *ui.Theme, path string) {
	name := workspaceDisplayName(path)
	short := recent.ShortPath(path, a.recentWorkspacesHome)
	current := a.root != "" && recent.SamePath(a.root, path)
	ui.Row(c).FillWidth().Height(48).Padding(0, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		b := ui.ButtonBase(c).Grow(1).FillHeight().Padding(4, 2).Gap(10).
			AlignItems(ui.Center).Cursor(ui.CursorPointer).
			Label(name).Tooltip(path)
		b.Children(func() {
			iconCol := t.TextMuted
			if current {
				iconCol = t.Accent
			}
			ui.Icon(c, iconFolder).FontSize(16).TextColor(iconCol).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, name).FontSize(13).Bold().SingleLine().TruncateMiddle().MinWidth(0)
					if current {
						ui.Text(c, locales.RecentWorkspacesCurrent()).FontSize(10).Bold().
							TextColor(t.Accent).Shrink(0)
					}
				})
				ui.Text(c, short).FontSize(11).TextColor(t.TextMuted).SingleLine().TruncateMiddle().MinWidth(0)
			})
		})
		if b.Clicked() {
			a.chooseRecentWorkspace(path)
		}

		rm := ui.ButtonBase(c).Size(24, 24).Center().Radius(5).
			Label(locales.RecentWorkspacesRemove()).Tooltip(locales.RecentWorkspacesRemove()).
			Cursor(ui.CursorPointer).KeepFocus().Shrink(0)
		rmColor := t.TextMuted
		if rm.Hovered() {
			rm.Background(t.SurfaceHover)
			rmColor = t.Text
		}
		rm.Children(func() {
			ui.Icon(c, iconClose).FontSize(13).TextColor(rmColor)
		})
		if rm.Clicked() {
			a.removeRecentWorkspace(path)
		}
	})
}

func (a *App) recentWorkspacesFooter(c *ui.Context, t *ui.Theme) {
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, locales.RecentWorkspacesHint()).FontSize(11).TextColor(t.TextMuted)
		ui.Spacer(c)
		if total := a.ensureRecentWorkspaces().Count(); total > 0 {
			ui.Text(c, locales.RecentWorkspacesCount(total)).FontSize(11).TextColor(t.TextMuted)
			clearBtn := ui.ButtonBase(c).Height(22).Padding(0, 8).Center().Radius(5).
				Label(locales.RecentWorkspacesClear()).Cursor(ui.CursorPointer).KeepFocus()
			if clearBtn.Hovered() {
				clearBtn.Background(t.SurfaceHover)
			}
			clearBtn.Children(func() {
				ui.Text(c, locales.RecentWorkspacesClear()).FontSize(11).TextColor(t.TextMuted)
			})
			if clearBtn.Clicked() {
				a.clearRecentWorkspaces()
			}
		}
	})
}
