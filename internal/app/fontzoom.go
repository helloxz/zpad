package app

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const (
	// fontWheelStep is how far a touchpad scrolls, in DIPs, for one step
	// of the editor's font size. A mouse wheel's notch steps once.
	fontWheelStep = 60
	// fontPinchStep is how much a pinch zooms, as the natural log of its
	// scale, for one step: about 8%.
	fontPinchStep = 0.08
)

// editorFontZoom changes the editor's font size with Cmd/Ctrl and the wheel,
// or with a touchpad's pinch, and takes the event so the editor does not
// scroll as well. The wheel without the modifier stays the editor's to
// scroll, and a pinch without it is the system's, not the editor's.
func (a *App) editorFontZoom(tab *Tab, ev ui.InputEvent) bool {
	if tab == nil || tab.preview || !a.shortcutsAllowed() || ev.Mods&ui.Cmd == 0 {
		return false
	}
	switch ev.Kind {
	case ui.InputScroll:
		if ev.DY == 0 {
			return false
		}
		if ev.Momentum {
			return true
		}
		if !ev.Precise {
			// A mouse wheel's notch steps once, whichever way it turns.
			steps := float32(1)
			if ev.DY > 0 {
				steps = -1
			}
			a.ChangeFontSize(steps)
			return true
		}
		// A touchpad moves in small, precise steps: add them up, and
		// start over when the fingers turn the other way, so that a turn
		// answers at once rather than after the old scroll is undone.
		delta := -ev.DY
		if a.fontWheel != 0 && (delta > 0) != (a.fontWheel > 0) {
			a.fontWheel = 0
		}
		a.fontWheel += delta
		steps := int(a.fontWheel / fontWheelStep)
		if steps != 0 {
			a.fontWheel -= float32(steps) * fontWheelStep
			a.ChangeFontSize(float32(steps))
		}
		return true
	case ui.InputZoom:
		// Windows sends a touchpad's pinch, and Ctrl with two fingers, as
		// zooming with Ctrl held. A pinch without the modifier, as macOS
		// sends it, is left alone.
		if ev.Scale <= 0 || ev.Scale == 1 || math.IsNaN(float64(ev.Scale)) {
			return false
		}
		delta := float32(math.Log(float64(ev.Scale)))
		if a.fontPinch != 0 && (delta > 0) != (a.fontPinch > 0) {
			a.fontPinch = 0
		}
		a.fontPinch += delta
		steps := int(a.fontPinch / fontPinchStep)
		if steps != 0 {
			a.fontPinch -= float32(steps) * fontPinchStep
			a.ChangeFontSize(float32(steps))
		}
		return true
	}
	return false
}
