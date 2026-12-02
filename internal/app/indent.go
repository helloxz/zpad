package app

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// indentSampleBytes is how much of a file its indentation is read from: the
// first lines say how the file is written, and the editor reads the same
// amount of the buffer for its own detection (mygo's indentSample).
const indentSampleBytes = 64 << 10

// indentation returns the indentation the document's text has, read once
// from its first indentSampleBytes and kept until the text is set again: an
// edit does not change how a file is written.
func (d *Document) indentation() editor.Indentation {
	if d.indentInit {
		return d.indent
	}
	d.indentInit = true
	d.indent = editor.Indentation{}
	if d.Buffer == nil {
		return d.indent
	}
	snap := d.Buffer.Snapshot()
	d.indent = editor.DetectIndent(snap.Slice(0, min(snap.Len(), indentSampleBytes)))
	return d.indent
}

// forgetIndent makes the next read of the indentation look at the text
// again, as when the file is opened again or its language changes.
func (d *Document) forgetIndent() {
	d.indentInit = false
}

// indentUnit is the text one level of indentation inserts: the file's own
// when it has an indentation and the setting asks for it, the settings'
// otherwise. A new or unindented file leaves the word to the settings, as
// the editor does.
func (a *App) indentUnit(doc *Document) string {
	if doc != nil && a.Settings.IndentDetect {
		switch ind := doc.indentation(); ind.Style {
		case editor.IndentTabs:
			return "\t"
		case editor.IndentSpaces:
			return strings.Repeat(" ", max(ind.Width, 1))
		}
	}
	return a.settingsIndentUnit()
}

// settingsIndentUnit is what the Tab Size and Indent settings ask for.
func (a *App) settingsIndentUnit() string {
	if a.Settings.UseTabs {
		return "\t"
	}
	n := a.Settings.TabSize
	if n < 1 {
		n = 4
	}
	return strings.Repeat(" ", n)
}
