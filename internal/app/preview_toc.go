package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/helloxz/zpad/locales"
)

const (
	// outlinePanelWidth is how wide the outline panel is, in DIPs, and
	// outlineRowHeight how tall one heading is.
	outlinePanelWidth float32 = 280
	outlineRowHeight  float32 = 26
	// outlineMaxHeight bounds the panel on a tall window: a long outline
	// scrolls rather than covering the preview.
	outlineMaxHeight float32 = 420
	// outlineMaxBytes keeps the outline responsive: parsing a document
	// this large for headings would stall the panel when it opens.
	outlineMaxBytes = 2 << 20
	// outlineAnchorPrefix names the anchors the outline jumps to, apart
	// from the headings' own slugs: a duplicate heading, which shares its
	// slug, still goes to the one clicked.
	outlineAnchorPrefix = "zpad-toc-"

	// outlineHoverDelay is how long the pointer rests on the outline
	// button before the panel opens, so that crossing the status bar does
	// not open it. outlineCloseDelay is how long the panel waits after the
	// pointer leaves both for the button or the panel, so that it can
	// cross the gap between them.
	outlineHoverDelay = 150 * time.Millisecond
	outlineCloseDelay = 250 * time.Millisecond
)

// tocHeading is one heading the outline lists: its text, level, block, 0-based
// source line and the anchor that scrolls the preview to it.
type tocHeading struct {
	level  int
	text   string
	block  int
	line   int
	anchor string
}

// tocHeadings returns the document's headings, parsed again only when the
// buffer changed. It reports false when the text is too large to outline.
// The parser document is dropped after the headings are taken: the outline
// keeps their text, not a second parse of the whole document.
func (d *Document) tocHeadings() ([]tocHeading, bool) {
	version := d.Buffer.Version()
	if d.tocLoaded && d.tocVersion == version {
		return d.toc, !d.tocTooLarge
	}
	d.tocVersion = version
	d.tocLoaded = true
	clear(d.toc)
	d.toc = d.toc[:0]
	text := d.PreviewText()
	d.tocTooLarge = len(text) > outlineMaxBytes
	if d.tocTooLarge {
		return d.toc, false
	}
	p := parser.New(parser.Default)
	p.Set(text)
	scanOff, scanLine := 0, 0
	for i := 1; i < p.Len(); i++ {
		b := p.Block(i)
		if b.Kind != parser.Heading {
			continue
		}
		title := strings.TrimSpace(parser.PlainText(p.Inlines(i)))
		if title == "" {
			continue
		}
		off := min(max(b.Start, 0), len(text))
		if off < scanOff {
			scanOff, scanLine = 0, 0
		}
		scanLine += strings.Count(text[scanOff:off], "\n")
		scanOff = off
		d.toc = append(d.toc, tocHeading{
			level:  b.Level,
			text:   title,
			block:  i,
			line:   scanLine,
			anchor: outlineAnchorPrefix + strconv.Itoa(i),
		})
	}
	return d.toc, true
}

// tocAnchorBlock scrolls to the heading an outline anchor names, and
// leaves every other anchor to the view's own heading lookup. Its anchors
// carry the heading's block, so duplicate headings stay precise.
func tocAnchorBlock(d *parser.Document, name string) int {
	if !strings.HasPrefix(name, outlineAnchorPrefix) {
		return -1
	}
	i, err := strconv.Atoi(strings.TrimPrefix(name, outlineAnchorPrefix))
	if err != nil || i <= 0 || i >= d.Len() || d.Block(i).Kind != parser.Heading {
		return -1
	}
	return i
}

// outlineButton shows the preview's headings in a panel over the status
// bar. Only a preview has an outline, so the bar shows it beside the
// preview button, and not otherwise. Resting on the button opens the
// panel, which stays while the pointer is on it; a click pins it open.
func (a *App) outlineButton(c *ui.Context, t *ui.Theme, tab *Tab) {
	if tab == nil || !tab.preview || !isMarkdownDoc(tab.doc) {
		return
	}
	now := c.Now()
	label := locales.DocumentOutline()
	b := ui.ButtonBase(c.Key("markdown-outline")).Size(20, 20).Center().Radius(4).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	color := t.TextMuted
	if tab.tocOpen {
		b.Background(t.SurfaceHover)
		color = t.Accent
	} else if b.Hovered() {
		b.Background(t.SurfaceHover)
		color = t.Text
	}
	b.Children(func() {
		ui.Icon(c, iconOutline).FontSize(13).TextColor(color)
	})

	hovered := b.Hovered()
	// A panel dismissed by a click outside, Escape or leaving the
	// preview is not pinned any more. tocHoverAt stays: it times the
	// rest on the button that opens the panel.
	if !tab.tocOpen {
		tab.tocPinned = false
		tab.tocLeaveAt = time.Time{}
	}
	if hovered {
		tab.tocLeaveAt = time.Time{}
		if !tab.tocOpen {
			switch wait := outlineHoverDelay - now.Sub(tab.tocHoverAt); {
			case tab.tocHoverAt.IsZero():
				tab.tocHoverAt = now
				c.After(outlineHoverDelay)
			case wait > 0:
				c.After(wait)
			default:
				tab.tocOpen, tab.tocHoverAt = true, time.Time{}
				tab.tocList = ui.ListState{}
			}
		}
	} else {
		tab.tocHoverAt = time.Time{}
	}
	if b.Clicked() {
		switch {
		case !tab.tocOpen:
			tab.tocOpen, tab.tocPinned = true, true
			tab.tocList = ui.ListState{}
		case tab.tocPinned:
			tab.tocOpen, tab.tocPinned = false, false
		default:
			// Opened by resting on the button: a click keeps it.
			tab.tocPinned = true
		}
	}

	var panelHovered bool
	ui.PopoverBase(c, b, &tab.tocOpen, func(panel ui.Element) {
		styleOutlinePanel(panel, t)
		panelHovered = panel.Hovered()
		a.outlinePanel(c, t, tab)
	})

	if tab.tocOpen && !tab.tocPinned && !hovered && !panelHovered {
		switch wait := tab.tocLeaveAt.Sub(now); {
		case tab.tocLeaveAt.IsZero():
			tab.tocLeaveAt = now.Add(outlineCloseDelay)
			c.After(outlineCloseDelay)
		case wait > 0:
			c.After(wait)
		default:
			tab.tocOpen, tab.tocLeaveAt = false, time.Time{}
		}
	} else if hovered || panelHovered {
		tab.tocLeaveAt = time.Time{}
	}
}

// styleOutlinePanel gives the outline the look of MyGo's Popover, which
// cannot report whether the pointer is on its panel.
func styleOutlinePanel(panel ui.Element, t *ui.Theme) {
	panel.Margin(t.Space(1), 0, 0, 0).Padding(t.Space(1)).
		Radius(t.Radius+2).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18))
}

// resetOutline closes the outline and forgets how it was opened, as the
// preview leaves or the document stops being Markdown.
func (tab *Tab) resetOutline() {
	tab.tocOpen = false
	tab.tocPinned = false
	tab.tocHoverAt = time.Time{}
	tab.tocLeaveAt = time.Time{}
}

// outlinePanel lists the headings of tab's document, indented by level.
// A click scrolls the preview to its heading and closes the panel.
func (a *App) outlinePanel(c *ui.Context, t *ui.Theme, tab *Tab) {
	if tab == nil || tab.doc == nil {
		return
	}
	headings, ok := tab.doc.tocHeadings()
	if !ok {
		ui.Text(c, locales.OutlineTooLarge()).FontSize(12).TextColor(t.TextMuted).
			Width(outlinePanelWidth).Padding(6, 10)
		return
	}
	if len(headings) == 0 {
		ui.Text(c, locales.NoHeadings()).FontSize(12).TextColor(t.TextMuted).
			Width(outlinePanelWidth).Padding(6, 10)
		return
	}
	_, windowHeight := c.Size()
	height := min(float32(len(headings))*outlineRowHeight, outlineMaxHeight)
	if windowHeight > 0 {
		height = min(height, windowHeight*0.6)
	}
	ui.List(c, &tab.tocList, len(headings), func(i int) {
		if i < 0 || i >= len(headings) {
			return
		}
		h := headings[i]
		row := ui.ButtonBase(c).FillWidth().Height(outlineRowHeight).
			Padding(0, 8).Radius(4).Label(h.text).Cursor(ui.CursorPointer)
		if row.Hovered() {
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			if indent := float32(h.level-1) * 12; indent > 0 {
				ui.Box(c).Width(indent).Shrink(0)
			}
			title := ui.Text(c, h.text).FontSize(12).SingleLine().TruncateMiddle().Grow(1)
			if h.level <= 2 {
				title.Bold()
			}
		})
		if row.Clicked() {
			a.jumpToHeading(tab, h)
		}
	}).Width(outlinePanelWidth).Height(height)
}

// jumpToHeading scrolls both the left editor and the right preview to h,
// placing the caret at the heading's start, and closes the outline.
func (a *App) jumpToHeading(tab *Tab, h tocHeading) {
	if tab == nil || tab.doc == nil || tab.doc.md == nil {
		return
	}
	line := min(max(h.line, 0), max(0, tab.doc.Buffer.LineCount()-1))
	tab.state.GoTo(editor.Pos{Line: line, Col: 0})
	tab.state.ScrollTo(line)
	tab.doc.md.Anchor = h.anchor
	tab.doc.md.AnchorVersion++
	// Keep the one-way scroll sync from overriding this explicit jump until
	// the editor scrolls again.
	tab.previewSyncEditorY = tab.state.ScrollY()
	tab.previewSyncInit = true
	tab.resetOutline()
	a.focusEditor = true
	a.update()
}
