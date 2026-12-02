package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/helloxz/zpad/internal/settings"
)

// Following the file is on by default, as the editors' own detections are:
// a file that indents is indented as it is written, and one that does not
// leaves the word to the settings.
func TestFollowFileIndentIsOnByDefault(t *testing.T) {
	if !settings.Default().IndentDetect {
		t.Fatal("IndentDetect is off by default")
	}
}

func TestConfigureEditorFollowsTheFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/a.txt", "a\n  b\n  c\n")
	tab := &Tab{doc: doc, state: &editor.State{Buffer: doc.Buffer}}
	a.configureEditor(tab, ui.LightTheme())
	if tab.state.Indent != editor.IndentDetect {
		t.Fatalf("indent %v, want IndentDetect", tab.state.Indent)
	}
	if tab.state.TabSize != 0 {
		t.Fatalf("tab size %d, want 0 so the file's width applies", tab.state.TabSize)
	}
}

// A new file and one whose lines all start at the left have no indentation
// to read, so the Tab Size and Indent settings keep the word.
func TestConfigureEditorUsesTheSettingsForAnUnindentedFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	for _, tc := range []struct{ name, text string }{
		{"new file", ""},
		{"unindented", "a\nb\n"},
	} {
		doc := docAt("/tmp/a.txt", tc.text)
		tab := &Tab{doc: doc, state: &editor.State{Buffer: doc.Buffer}}
		a.configureEditor(tab, ui.LightTheme())
		if tab.state.Indent != editor.IndentSpaces || tab.state.TabSize != 4 {
			t.Errorf("%s: indent %v, tab size %d, want the settings' spaces and 4",
				tc.name, tab.state.Indent, tab.state.TabSize)
		}
	}
}

func TestIndentUnitFollowsTheFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	for _, tc := range []struct {
		name, path, text, want string
	}{
		{"two spaces", "/tmp/a.txt", "a\n  b\n  c\n", "  "},
		{"four spaces", "/tmp/a.go", "a\n    b\n    c\n", "    "},
		{"tab", "/tmp/a.go", "a\n\tb\n\tc\n", "\t"},
	} {
		if got := a.indentUnit(docAt(tc.path, tc.text)); got != tc.want {
			t.Errorf("%s: indent unit %q, want %q", tc.name, got, tc.want)
		}
	}
}

// A file with no indentation of its own uses the settings, whatever its
// language: a new Go file starts with the spaces the settings name.
func TestIndentUnitUsesTheSettingsForAnUnindentedFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	for _, tc := range []struct{ name, path, text string }{
		{"new file", "/tmp/a.txt", ""},
		{"unindented go", "/tmp/a.go", "package a\n"},
		{"empty go", "/tmp/a.go", ""},
	} {
		if got := a.indentUnit(docAt(tc.path, tc.text)); got != "    " {
			t.Errorf("%s: indent unit %q, want four spaces", tc.name, got)
		}
	}
}

func TestIndentUnitUsesTheSettingsWhenNotFollowing(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.IndentDetect = false
	doc := docAt("/tmp/a.txt", "a\n  b\n  c\n")
	a.Settings.UseTabs = true
	if got := a.indentUnit(doc); got != "\t" {
		t.Errorf("with UseTabs: indent unit %q, want a tab", got)
	}
	a.Settings.UseTabs = false
	a.Settings.TabSize = 2
	if got := a.indentUnit(doc); got != "  " {
		t.Errorf("with TabSize 2: indent unit %q, want two spaces", got)
	}
}

// The indentation is read once per file, and again when the text is set,
// as when the file is reopened.
func TestIndentationIsReadAgainWhenTheTextIsSet(t *testing.T) {
	doc := docAt("/tmp/a.txt", "a\n  b\n  c\n")
	if got := doc.indentation(); got.Width != 2 {
		t.Fatalf("width %d, want 2", got.Width)
	}
	doc.Buffer.Reset("a\n\tb\n\tc\n")
	doc.setLanguage("/tmp/a.txt")
	if got := doc.indentation(); got.Style != editor.IndentTabs {
		t.Fatalf("style %v after the text was set, want tabs", got.Style)
	}
}
