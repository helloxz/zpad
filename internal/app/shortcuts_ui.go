package app

import (
	"errors"
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/helloxz/zpad/internal/shortcuts"
	"github.com/helloxz/zpad/locales"
)

// settingsShortcuts draws the keyboard shortcut section: one row for each
// action the user may remap, and a way back to the defaults.
func (a *App) settingsShortcuts(c *ui.Context, t *ui.Theme) {
	a.settingsSection(c, t, iconKeyboard, locales.ShortcutsSection(), func() {
		desc := ui.Row(c).FillWidth().Gap(t.Space(1)).AlignItems(ui.Center).
			Padding(t.Space(3.5), t.Space(4.5))
		desc.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
		desc.Children(func() {
			ui.Text(c, locales.ShortcutsDescription()).FontSize(12).
				TextColor(t.TextMuted).LineHeight(1.4).Grow(1)
			a.shortcutHelpButton(c, t)
		})
		for _, def := range shortcutDefs {
			def := def
			note, color := "", t.TextMuted
			if a.shortcutCapture == def.id && a.shortcutErr != "" {
				note, color = a.shortcutErr, t.Danger
			} else if a.shortcutWarnID == def.id && a.shortcutWarn != "" {
				note, color = a.shortcutWarn, t.Warning
			}
			a.shortcutRow(c, t, def, note, color, false)
		}
		a.settingRow(c, t, locales.ShortcutResetAll(), locales.ShortcutResetAllDescription(), true, func() {
			b := ui.Button(c, locales.ShortcutResetAll()).Cursor(ui.CursorPointer)
			if a.shortcutOverrides() == 0 {
				b.Disabled(true).DimDisabled(true)
			}
			if b.Clicked() {
				a.resetAllShortcuts()
			}
		})
	})
}

// shortcutRow is a settings row for one action: its title, a note on the
// same line that shortens with an ellipsis, and its controls. The note sits
// at the right of the title's room, just before the controls, so it reads
// as belonging to the key rather than to the name.
func (a *App) shortcutRow(c *ui.Context, t *ui.Theme, def shortcutDef, note string, noteColor ui.Color, last bool) {
	if settingsNarrow(c) {
		row := ui.Column(c).FillWidth().Padding(t.Space(3.5), t.Space(4)).
			Gap(t.Space(2.5))
		if !last {
			row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
		}
		row.Children(func() {
			label := ui.Row(c).FillWidth().AlignItems(ui.Center)
			label.Children(func() {
				a.shortcutLabel(c, t, def, note, noteColor)
			})
			ui.Row(c).FillWidth().Children(func() {
				a.shortcutControls(c, t, def)
			})
		})
		return
	}
	row := ui.Row(c).FillWidth().Padding(t.Space(4), t.Space(4.5)).
		Gap(t.Space(4)).AlignItems(ui.Center)
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
	}
	row.Children(func() {
		label := ui.Row(c).Grow(1).AlignItems(ui.Center)
		label.Children(func() {
			a.shortcutLabel(c, t, def, note, noteColor)
		})
		ui.Row(c).Width(240).Shrink(0).Justify(ui.End).Children(func() {
			a.shortcutControls(c, t, def)
		})
	})
}

// shortcutLabel draws the action's name and, right before the controls, its
// note: one line, shortened with an ellipsis, with the whole note as its
// tooltip.
func (a *App) shortcutLabel(c *ui.Context, t *ui.Theme, def shortcutDef, note string, noteColor ui.Color) {
	ui.Text(c, def.title()).FontSize(13).Bold()
	if note == "" {
		return
	}
	ui.Spacer(c)
	ui.Text(c, note).FontSize(11).TextColor(noteColor).SingleLine().
		Tooltip(note).MaxWidth(300).Shrink(1)
}

// shortcutControls draws one action's key and the buttons that change it.
func (a *App) shortcutControls(c *ui.Context, t *ui.Theme, def shortcutDef) {
	if a.shortcutCapture == def.id {
		a.shortcutRecorder(c, t, def)
		return
	}
	ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
		label := a.shortcutDisplay(def.id)
		unset := label == ""
		if unset {
			label = locales.ShortcutNotSet()
		}
		b := ui.ButtonBase(c).Width(132).Height(30).Padding(0, t.Space(2)).Center().
			Radius(t.Radius).Border(1, t.Border).Background(t.Background).
			Label(def.title()).Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(t.SurfaceHover)
		}
		b.Children(func() {
			color := t.Text
			if unset {
				color = t.TextMuted
			}
			ui.Text(c, label).FontSize(12).TextColor(color).SingleLine()
		})
		if b.Clicked() {
			a.startShortcutCapture(def.id)
		}

		clear := ui.ButtonBase(c).Size(28, 28).Center().Radius(6).
			Label(locales.ShortcutClear()).Tooltip(locales.ShortcutClear()).
			Cursor(ui.CursorPointer)
		if clear.Hovered() {
			clear.Background(t.SurfaceHover)
		}
		clear.Children(func() {
			ui.Icon(c, iconClose).FontSize(12).TextColor(t.TextMuted)
		})
		if clear.Clicked() {
			a.clearShortcut(def.id)
		}

		reset := ui.ButtonBase(c).Size(28, 28).Center().Radius(6).
			Label(locales.ShortcutReset()).Tooltip(locales.ShortcutReset()).
			Cursor(ui.CursorPointer)
		if !a.shortcutHasOverride(def.id) {
			reset.Disabled(true).DimDisabled(true)
		} else if reset.Hovered() {
			reset.Background(t.SurfaceHover)
		}
		reset.Children(func() {
			ui.Icon(c, iconUndo).FontSize(12).TextColor(t.TextMuted)
		})
		if reset.Clicked() {
			a.resetShortcut(def.id)
		}
	})
}

// shortcutRecorder is the field that takes the next key while an action is
// being recorded. Its border turns red while the last key could not be
// used; the reason is on the row's own line.
func (a *App) shortcutRecorder(c *ui.Context, t *ui.Theme, def shortcutDef) {
	border := t.Accent
	if a.shortcutErr != "" {
		border = t.Danger
	}
	box := ui.Box(c).Width(190).Height(30).Center().Radius(t.Radius).
		Background(t.SurfaceHover).Border(1, border).Focusable().
		Label(def.title()).
		HandleInput(func(ev ui.InputEvent) bool { return a.shortcutCaptureInput(def.id, ev) })
	box.Bind(&a.shortcutRecordRef)
	box.Children(func() {
		ui.Text(c, locales.ShortcutRecording()).FontSize(12).TextColor(t.Accent)
	})
	a.shortcutRecordRef.Focus(c)
}

// shortcutHelpButton is the info icon after the section's description: its
// tooltip tells once how recording works, so no row keeps a hint of its
// own.
func (a *App) shortcutHelpButton(c *ui.Context, t *ui.Theme) {
	b := ui.ButtonBase(c).Size(18, 18).Center().Radius(4).
		Label(locales.ShortcutHelp()).Tooltip(locales.ShortcutHelp()).
		Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Icon(c, iconInfo).FontSize(14).TextColor(t.TextMuted)
	})
}

// shortcutCaptureInput reads one event of the recorder.
func (a *App) shortcutCaptureInput(id shortcutAction, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown {
		return ev.Kind == ui.InputText || ev.Kind == ui.InputCompose
	}
	if ev.Key == ui.KeyUnknown {
		return true
	}
	if ev.Key == ui.KeyEscape && ev.Mods == 0 {
		a.cancelShortcutCapture()
		return true
	}
	if (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0 {
		a.clearShortcut(id)
		return true
	}
	combo, err := shortcuts.FromEvent(ev)
	if err != nil {
		a.setShortcutError(err)
		return true
	}
	if err := shortcuts.Validate(combo); err != nil {
		a.setShortcutError(err)
		return true
	}
	if err := a.validateShortcut(id, combo); err != nil {
		a.shortcutErr = err.Error()
		a.update()
		return true
	}
	spec := shortcuts.Format(combo)
	def, _ := shortcutDefFor(id)
	note := ""
	if spec != def.def {
		if a.shortcutConflictsWithEditor(combo) {
			note = locales.ShortcutEditorConflict()
		}
		if a.shortcutAltTypesText(combo) {
			if note != "" {
				note += " "
			}
			note += locales.ShortcutMacOption()
		}
	}
	a.assignShortcut(id, spec, note)
	return true
}

// setShortcutError names in the settings what the recorder could not take.
func (a *App) setShortcutError(err error) {
	switch {
	case errors.Is(err, shortcuts.ErrNeedsModifier):
		a.shortcutErr = locales.ShortcutNeedsModifier()
	case errors.Is(err, shortcuts.ErrModifierOnly):
		a.shortcutErr = locales.ShortcutModifierOnly()
	case errors.Is(err, shortcuts.ErrUnknownKey), errors.Is(err, shortcuts.ErrInvalid):
		a.shortcutErr = locales.ShortcutUnsupportedKey()
	default:
		a.shortcutErr = err.Error()
	}
	a.update()
}

// validateShortcut reports whether an action may take combo: not a key the
// system or a fixed menu item holds, and not another action's.
func (a *App) validateShortcut(id shortcutAction, combo shortcuts.Combo) error {
	target, ok := targetOf(combo)
	if !ok {
		return errors.New(locales.ShortcutUnsupportedKey())
	}
	if runtime.GOOS != "darwin" && combo.Mods&shortcuts.Super != 0 {
		return errors.New(locales.ShortcutReserved())
	}
	for _, spec := range reservedShortcuts() {
		c, err := shortcuts.Parse(spec)
		if err != nil {
			continue
		}
		if t, ok := targetOf(c); ok && t == target {
			return errors.New(locales.ShortcutReserved())
		}
	}
	for _, def := range shortcutDefs {
		if def.id == id {
			continue
		}
		if t, ok := a.shortcutTargetOf(def.id); ok && t == target {
			return errors.New(locales.ShortcutConflict(def.title()))
		}
	}
	return nil
}

// reservedShortcuts are the keys the system or a fixed menu item uses. The
// shortcuts the user may remap are not here; those are checked against
// their current values.
func reservedShortcuts() []string {
	specs := []string{
		"CmdOrCtrl+N", "CmdOrCtrl+O", "CmdOrCtrl+Shift+O", "CmdOrCtrl+Alt+O",
		"CmdOrCtrl+S", "CmdOrCtrl+Shift+S", "CmdOrCtrl+W",
		"CmdOrCtrl+,", "CmdOrCtrl+F", "CmdOrCtrl+Shift+B",
		"CmdOrCtrl+Z", "CmdOrCtrl+Shift+Z", "CmdOrCtrl+Y",
		"CmdOrCtrl+X", "CmdOrCtrl+C", "CmdOrCtrl+V", "CmdOrCtrl+A",
		"CmdOrCtrl+=", "CmdOrCtrl+-", "CmdOrCtrl+0",
	}
	if runtime.GOOS == "darwin" {
		specs = append(specs,
			"CmdOrCtrl+Q", "CmdOrCtrl+H", "CmdOrCtrl+M",
			"CmdOrCtrl+Space", "CmdOrCtrl+Tab", "CmdOrCtrl+`",
			"CmdOrCtrl+Shift+3", "CmdOrCtrl+Shift+4", "CmdOrCtrl+Shift+5",
			"CmdOrCtrl+Alt+Escape", "CmdOrCtrl+Ctrl+F",
		)
	} else {
		specs = append(specs,
			"Alt+F4", "Alt+Space", "Ctrl+Alt+Delete", "Alt+Tab",
			"Ctrl+Shift+Escape", "Ctrl+Escape", "F10", "Shift+F10",
		)
	}
	return specs
}

// shortcutConflictsWithEditor reports whether combo is one of the editor's
// own keys. The user may still take it: the app's key runs first, and the
// settings say so after it is saved.
func (a *App) shortcutConflictsWithEditor(combo shortcuts.Combo) bool {
	target, ok := targetOf(combo)
	if !ok {
		return false
	}
	for _, b := range editor.DefaultBindings() {
		// A binding with ThenKey set starts a chord: taking its first key
		// breaks the chord too.
		if b.Mods == target.mods && b.Key == target.key {
			return true
		}
	}
	return false
}

// shortcutAltTypesText reports whether combo is Option and a key that types
// a character on macOS, which would take that character away from typing.
func (a *App) shortcutAltTypesText(combo shortcuts.Combo) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	if combo.Mods&shortcuts.Alt == 0 || combo.Mods&(shortcuts.CmdOrCtrl|shortcuts.Ctrl) != 0 {
		return false
	}
	return len([]rune(combo.Key)) == 1
}

// startShortcutCapture takes the menu's keys away and waits for one.
func (a *App) startShortcutCapture(id shortcutAction) {
	a.shortcutCapture = id
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.installCaptureMenu()
	a.update()
}

// cancelShortcutCapture leaves the action as it was.
func (a *App) cancelShortcutCapture() {
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.InstallMenu()
	a.update()
}

// endShortcutCapture stops a recording without a new key, as closing the
// settings does, and puts the menu back.
func (a *App) endShortcutCapture() {
	if a.shortcutCapture == "" {
		return
	}
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.InstallMenu()
}

// assignShortcut stores spec, or drops the override when spec is the
// action's default. note leaves a message under the row.
func (a *App) assignShortcut(id shortcutAction, spec, note string) {
	def, _ := shortcutDefFor(id)
	if spec == def.def {
		delete(a.Settings.Shortcuts, string(id))
	} else {
		if a.Settings.Shortcuts == nil {
			a.Settings.Shortcuts = map[string]string{}
		}
		a.Settings.Shortcuts[string(id)] = spec
	}
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = note
	a.shortcutWarnID = ""
	if note != "" {
		a.shortcutWarnID = id
	}
	a.saveSettings()
	a.applyShortcuts()
}

// clearShortcut gives the action no key at all.
func (a *App) clearShortcut(id shortcutAction) {
	def, _ := shortcutDefFor(id)
	if def.def == "" {
		delete(a.Settings.Shortcuts, string(id))
	} else {
		if a.Settings.Shortcuts == nil {
			a.Settings.Shortcuts = map[string]string{}
		}
		a.Settings.Shortcuts[string(id)] = ""
	}
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.saveSettings()
	a.applyShortcuts()
}

// resetShortcut drops one action's override.
func (a *App) resetShortcut(id shortcutAction) {
	delete(a.Settings.Shortcuts, string(id))
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.saveSettings()
	a.applyShortcuts()
}

// resetAllShortcuts drops every override.
func (a *App) resetAllShortcuts() {
	a.Settings.Shortcuts = nil
	a.shortcutCapture = ""
	a.shortcutErr = ""
	a.shortcutWarn = ""
	a.shortcutWarnID = ""
	a.saveSettings()
	a.applyShortcuts()
}

// shortcutHasOverride reports whether an action has a setting of its own.
func (a *App) shortcutHasOverride(id shortcutAction) bool {
	_, ok := a.Settings.Shortcuts[string(id)]
	return ok
}

// shortcutOverrides is how many actions have a setting of their own.
func (a *App) shortcutOverrides() int {
	return len(a.Settings.Shortcuts)
}
