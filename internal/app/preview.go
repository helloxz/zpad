package app

import (
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/helloxz/zpad/internal/theme"
	"github.com/helloxz/zpad/locales"
)

// openExternal opens a web or mail address with the system's handler. It is
// a variable so tests can record the address without leaving the app.
var openExternal = mygo.Shell.OpenExternal

const (
	// markdownPreviewWidth is the reading width of the rendered text, which
	// stays centered in a wider pane.
	markdownPreviewWidth float32 = 820
	// markdownTableMaxPixels is how wide a table column may grow, in DIPs.
	// The Markdown view measures TableMaxColumn in ems, so the preview
	// divides this by its font size, keeping a column about this wide at
	// every font size.
	markdownTableMaxPixels float32 = 600
	// markdownPreviewMaxBytes and markdownPreviewMaxLines keep the preview
	// responsive: the Markdown view builds every block each frame, which is
	// right for a README and too much for a whole book.
	markdownPreviewMaxBytes = 1 << 20
	markdownPreviewMaxLines = 10_000
	// previewSplitMinWidth is the preferred minimum width of each side in
	// a tab's side-by-side Markdown split; narrow panes clamp below this so
	// both sides remain visible.
	previewSplitMinWidth float32 = 120
	// previewDebounceThreshold and previewDebounceDelay keep typing smooth
	// in longer Markdown files while small notes update on every keystroke.
	previewDebounceThreshold = 16 << 10
	previewDebounceDelay     = 200 * time.Millisecond
	// previewSyncEpsilon avoids chasing sub-pixel jitter when deciding
	// whether the editor scrolled.
	previewSyncEpsilon = 0.5
)

// previewSyncAnchor pairs a top-level Markdown block's 0-based source line
// with its Y offset inside the preview scroll container's content.
type previewSyncAnchor struct {
	line     int
	previewY float32
}

// previewAnchorCollector records top-level block positions while markdown.View
// builds a tab's preview.
type previewAnchorCollector struct {
	src        string
	contentTop float32
	hasContent bool
	scanOff    int
	scanLine   int
	anchors    []previewSyncAnchor
}

func (col *previewAnchorCollector) lineAt(off int) int {
	if off < 0 {
		off = 0
	}
	if off > len(col.src) {
		off = len(col.src)
	}
	if off < col.scanOff {
		col.scanOff, col.scanLine = 0, 0
	}
	col.scanLine += strings.Count(col.src[col.scanOff:off], "\n")
	col.scanOff = off
	return col.scanLine
}

func (col *previewAnchorCollector) add(line int, previewY float32) {
	if n := len(col.anchors); n > 0 {
		prev := col.anchors[n-1]
		if line <= prev.line {
			return
		}
		if previewY < prev.previewY {
			previewY = prev.previewY
		}
	}
	col.anchors = append(col.anchors, previewSyncAnchor{line: line, previewY: previewY})
}

// isMarkdownPath reports whether path is Markdown the preview renders. MDX
// keeps the editor: its JSX would show as plain text.
func isMarkdownPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mkd":
		return true
	}
	return false
}

// isMarkdownDoc reports whether doc is Markdown: a file whose name says so,
// or an untitled document given Markdown as its language in the status bar.
// Until it has a path, that choice is the only thing that says what the text
// is, so the preview has to go by it.
func isMarkdownDoc(doc *Document) bool {
	if doc == nil {
		return false
	}
	if doc.Path != "" {
		return isMarkdownPath(doc.Path)
	}
	return doc.Language != nil && doc.Language.Name == "Markdown"
}

// canPreviewTab reports whether tab can show a preview now. A preview that
// is already showing can always return to the source, even when the text
// has grown past the limit.
func (a *App) canPreviewTab(tab *Tab) bool {
	if tab == nil || !isMarkdownDoc(tab.doc) {
		return false
	}
	if tab.preview {
		return true
	}
	return tab.doc.Buffer.Len() <= markdownPreviewMaxBytes &&
		tab.doc.Buffer.LineCount() <= markdownPreviewMaxLines
}

// clearPreviewIfNotMarkdown returns tabs to the editor when a save-as,
// rename, or an untitled document's language choice stops their document
// being Markdown: there would be no preview control left to switch them back.
func (a *App) clearPreviewIfNotMarkdown(doc *Document) {
	if doc == nil || isMarkdownDoc(doc) {
		return
	}
	for _, p := range []*Pane{&a.left, &a.right} {
		for _, tab := range p.tabs {
			if tab.doc != doc || !tab.preview {
				continue
			}
			tab.preview = false
			tab.resetOutline()
			tab.resetPreviewSync()
			if a.activeTab() == tab {
				a.focusEditor = true
			}
		}
	}
	a.dropPreviewOptions(doc)
}

// ToggleMarkdownPreview shows the active Markdown tab as rendered Markdown,
// or returns it to the editor.
func (a *App) ToggleMarkdownPreview() {
	tab := a.activeTab()
	if tab == nil || !isMarkdownDoc(tab.doc) {
		return
	}
	if !a.canPreviewTab(tab) {
		a.SetToast(locales.PreviewTooLarge())
		return
	}
	a.toggleTabPreview(tab)
}

// toggleTabPreview toggles a Markdown tab between source-only and side-by-side
// editing with live preview.
func (a *App) toggleTabPreview(tab *Tab) {
	if !a.canPreviewTab(tab) {
		return
	}
	tab.preview = !tab.preview
	tab.resetPreviewSync()
	if !tab.preview {
		tab.resetOutline()
		a.dropPreviewOptions(tab.doc)
	}
	a.focusEditor = true
	a.updateTitle()
	a.update()
}

func (tab *Tab) resetPreviewSync() {
	tab.previewAnchors = nil
	tab.previewSyncInit = false
	tab.previewSyncAnchorFrame = 0
}

// dropPreviewOptions frees what a document's preview loaded, its decoded
// bitmaps included, once no tab shows it any more: editing needs none of it.
// A preview opened again builds the options anew, retrying the images that
// failed and decoding recent remote ones from temporary files on disk.
func (a *App) dropPreviewOptions(doc *Document) {
	if doc == nil {
		return
	}
	for _, p := range []*Pane{&a.left, &a.right} {
		for _, tab := range p.tabs {
			if tab.doc == doc && tab.preview {
				return
			}
		}
	}
	hadImages := doc.mdLoadedImage.Swap(false)
	doc.md = nil
	doc.mdThemeUI = nil
	doc.previewText = ""
	doc.previewLoaded = false
	doc.previewDirtyAt = time.Time{}
	doc.previewPendingVer = 0
	doc.toc = doc.toc[:0]
	doc.tocLoaded = false
	doc.tocVersion = 0
	doc.tocTooLarge = false
	if !a.hasOpenMarkdownDoc() {
		previewImages.clear()
	}
	if hadImages {
		scheduleLargeDocGC()
	}
}

func (a *App) hasOpenMarkdownDoc() bool {
	for _, p := range []*Pane{&a.left, &a.right} {
		for _, tab := range p.tabs {
			if isMarkdownDoc(tab.doc) {
				return true
			}
		}
	}
	return false
}

// PreviewText returns the buffer's text, copied only when it has changed.
func (d *Document) PreviewText() string {
	version := d.Buffer.Version()
	if !d.previewLoaded || version != d.previewVersion {
		d.previewText = d.Buffer.String()
		d.previewVersion = version
		d.previewLoaded = true
		d.previewDirtyAt = time.Time{}
		d.previewPendingVer = 0
	}
	return d.previewText
}

// livePreviewText returns the text to render in the live preview pane,
// debouncing edits in larger documents so typing in the editor stays smooth.
func (d *Document) livePreviewText(c *ui.Context) string {
	version := d.Buffer.Version()
	if !d.previewLoaded || version == d.previewVersion {
		return d.PreviewText()
	}
	if d.Buffer.Len() <= previewDebounceThreshold {
		return d.PreviewText()
	}
	now := c.Now()
	if d.previewDirtyAt.IsZero() || d.previewPendingVer != version {
		d.previewDirtyAt = now
		d.previewPendingVer = version
		c.After(previewDebounceDelay)
		return d.previewText
	}
	if wait := previewDebounceDelay - now.Sub(d.previewDirtyAt); wait > 0 {
		c.After(wait)
		return d.previewText
	}
	return d.PreviewText()
}

// markdownOptions returns the document's preview options, creating them
// when the document's path changes, and gives them the window's theme.
func (a *App) markdownOptions(doc *Document, t *ui.Theme) *markdown.Options {
	if doc.md == nil || doc.mdPath != doc.Path {
		dir := a.root
		if doc.Path != "" {
			dir = filepath.Dir(doc.Path)
		}
		opts := &markdown.Options{LoadImage: func(raw string) (ui.ImageSource, error) {
			// Markdown written for GitHub often escapes spaces in image
			// paths; decode those before looking the file up. Addresses
			// keep their escapes, which mean something in a URL.
			if !strings.HasPrefix(raw, "data:") &&
				!strings.HasPrefix(raw, "http://") &&
				!strings.HasPrefix(raw, "https://") &&
				!strings.HasPrefix(raw, "//") {
				if decoded, err := url.PathUnescape(raw); err == nil {
					raw = decoded
				}
			}
			src, err := loadPreviewImage(dir, raw)
			if err == nil && src != nil {
				doc.mdLoadedImage.Store(true)
			}
			return src, err
		}}
		opts.OnLink = func(raw string) { a.openMarkdownLink(doc, raw) }
		opts.AnchorBlock = tocAnchorBlock
		opts.Block = a.collectPreviewAnchor
		doc.mdLoadedImage.Store(false)
		doc.md = opts
		doc.mdPath = doc.Path
		doc.mdThemeUI = nil
	}
	if doc.md.Theme == nil || doc.mdThemeUI != t ||
		doc.mdFontSize != a.Settings.FontSize || doc.mdFontFamily != a.Settings.FontFamily {
		previewTheme := markdown.DefaultTheme(t)
		previewTheme.FontSize = a.Settings.FontSize + 2
		previewTheme.LineHeight = 1.6
		previewTheme.CodeFont = a.Settings.FontFamily
		previewTheme.CodeColors = theme.EditorTheme(t)
		// The component's default is 24em, which wraps a table cell after
		// about 360 DIPs at the default size and leaves most of the reading
		// width empty.
		previewTheme.TableMaxColumn = markdownTableMaxPixels / previewTheme.FontSize
		doc.md.Theme = previewTheme
		doc.mdThemeUI = t
		doc.mdFontSize = a.Settings.FontSize
		doc.mdFontFamily = a.Settings.FontFamily
	}
	return doc.md
}

// collectPreviewAnchor places a zero-height probe before each visible
// top-level block so one-way scroll sync can map source lines to rendered Y
// offsets without altering layout.
func (a *App) collectPreviewAnchor(c *ui.Context, d *parser.Document, i int) bool {
	col := a.previewCollector
	if col == nil {
		return false
	}
	b := d.Block(i)
	if b.Parent != 0 {
		return false
	}
	if b.Kind == parser.FootnoteDefinition ||
		b.Kind == parser.Frontmatter ||
		(b.Kind == parser.Paragraph && d.LineCount(i) == 0) {
		return false
	}
	m := ui.Box(c).Key(i).Size(1, 0)
	if col.hasContent {
		r := m.LayoutBounds()
		if r.W > 0 {
			py := max(float32(0), r.Y-col.contentTop)
			col.add(col.lineAt(b.Start), py)
		}
	}
	return false
}

// syncPreviewScroll keeps the preview aligned with the editor when the editor
// scrolls (one-way sync: scrolling the preview alone never moves the editor).
func syncPreviewScroll(c *ui.Context, tab *Tab) {
	if tab == nil || tab.doc == nil || tab.state == nil {
		return
	}
	curY := tab.state.ScrollY()
	if !tab.previewSyncInit {
		if curY <= previewSyncEpsilon {
			tab.previewScroll.Y = 0
			tab.previewSyncEditorY = curY
			tab.previewSyncInit = true
			return
		}
		if len(tab.previewAnchors) > 0 && tab.previewScroll.MaxY > 0 {
			tab.previewScroll.Y = mapEditorScrollToPreview(tab, curY)
			tab.previewSyncEditorY = curY
			tab.previewSyncInit = true
			return
		}
		if tab.previewScroll.MaxY > 0 {
			tab.previewScroll.Y = mapEditorScrollToPreview(tab, curY)
		}
		tab.previewSyncAnchorFrame++
		if tab.previewSyncAnchorFrame <= 2 {
			c.AnimationFrame()
		} else {
			tab.previewSyncEditorY = curY
			tab.previewSyncInit = true
		}
		return
	}
	if math.Abs(curY-tab.previewSyncEditorY) <= previewSyncEpsilon {
		return
	}
	tab.previewScroll.Y = mapEditorScrollToPreview(tab, curY)
	tab.previewSyncEditorY = curY
}

// mapEditorScrollToPreview maps an editor vertical scroll offset (in DIPs) to
// the preview's scroll offset by piecewise-linear interpolation over top-level
// Markdown block anchors, falling back to proportional scrolling before anchors
// have been measured.
func mapEditorScrollToPreview(tab *Tab, editorY float64) float32 {
	maxPreview := tab.previewScroll.MaxY
	if maxPreview <= 0 || editorY <= 0 {
		return 0
	}
	lineCount := tab.doc.Buffer.LineCount()
	editorTotal := tab.state.LineTop(lineCount)
	viewH := tab.state.ViewportHeight()
	editorBottom := editorTotal - viewH
	if editorBottom <= 0 {
		if editorTotal <= 0 {
			return 0
		}
		return clampPreviewY(float32(editorY/editorTotal)*maxPreview, maxPreview)
	}
	if editorY >= editorBottom {
		return maxPreview
	}

	anchors := tab.previewAnchors
	if len(anchors) == 0 {
		return clampPreviewY(float32(editorY/editorBottom)*maxPreview, maxPreview)
	}

	prevE := 0.0
	prevP := float32(0)
	for _, a := range anchors {
		line := min(max(a.line, 0), lineCount)
		e := tab.state.LineTop(line)
		if e >= editorBottom {
			break
		}
		if e < prevE {
			e = prevE
		}
		if editorY <= e {
			if e <= prevE {
				return clampPreviewY(a.previewY, maxPreview)
			}
			t := (editorY - prevE) / (e - prevE)
			return clampPreviewY(prevP+float32(t)*(a.previewY-prevP), maxPreview)
		}
		prevE = e
		prevP = a.previewY
	}
	if editorBottom <= prevE {
		return clampPreviewY(prevP, maxPreview)
	}
	t := (editorY - prevE) / (editorBottom - prevE)
	return clampPreviewY(prevP+float32(t)*(maxPreview-prevP), maxPreview)
}

func clampPreviewY(y, maxY float32) float32 {
	if y < 0 {
		return 0
	}
	if y > maxY {
		return maxY
	}
	return y
}

// markdownPreview builds the scrollable rendered document beside the editor.
// pane keys the view, so the same document previewed in both window panes keeps
// two view states.
func (a *App) markdownPreview(c *ui.Context, t *ui.Theme, tab *Tab, pane int) ui.Element {
	opts := a.markdownOptions(tab.doc, t)
	text := tab.doc.livePreviewText(c)
	syncPreviewScroll(c, tab)
	sc := ui.Scroll(c).Key(fmt.Sprintf("markdown-preview-%s-%d", tab.doc.ID, pane)).
		Grow(1).FillWidth().MinHeight(0).TrackScroll(&tab.previewScroll).Focusable()
	sc.Children(func() {
		colBox := ui.Column(c).Key(fmt.Sprintf("markdown-preview-body-%s-%d", tab.doc.ID, pane)).
			FillWidth().MaxWidth(markdownPreviewWidth).
			AlignSelf(ui.Center).AlignItems(ui.Stretch).Padding(20, 24, 36, 24)
		bodyRect := colBox.LayoutBounds()
		collector := previewAnchorCollector{
			src:        text,
			contentTop: bodyRect.Y,
			hasContent: bodyRect.H > 0,
			anchors:    tab.previewAnchors[:0],
		}
		colBox.Children(func() {
			prev := a.previewCollector
			a.previewCollector = &collector
			defer func() { a.previewCollector = prev }()
			markdown.View(c, text, opts)
		})
		// Anchor is a one-shot jump request: clear it once markdown.View has
		// consumed it so switching tabs or editing later does not snap the
		// preview back to an old outline heading or #link.
		opts.Anchor = ""
		if collector.hasContent {
			tab.previewAnchors = collector.anchors
		}
	})
	return sc
}

// previewButton toggles the active Markdown tab's preview, beside the
// language it belongs to. Other files have no such action, so the status
// bar shows nothing for them.
func (a *App) previewButton(c *ui.Context, t *ui.Theme, tab *Tab) {
	if tab == nil || !isMarkdownDoc(tab.doc) {
		return
	}
	can := a.canPreviewTab(tab)
	label := locales.PreviewMarkdown()
	shortcut := a.markdownPreviewShortcut()
	tip := label
	if shortcut != "" {
		tip += " (" + shortcut + ")"
	}
	if tab.preview {
		label = locales.BackToSource()
		tip = label
		if shortcut != "" {
			tip += " (" + shortcut + ")"
		}
	} else if !can {
		tip = locales.PreviewTooLarge()
	}
	b := ui.ButtonBase(c.Key("markdown-preview")).Size(20, 20).Center().Radius(4).
		Label(label).Tooltip(tip).
		Cursor(ui.CursorPointer).Disabled(!can)
	b = a.ApplyKeyShortcut(b, shortcutMarkdownPreview)
	color := t.TextMuted
	if tab.preview {
		b.Background(t.SurfaceHover)
		color = t.Accent
	} else if b.Hovered() {
		b.Background(t.SurfaceHover)
		color = t.Text
	}
	b.Children(func() {
		ui.Icon(c, iconPreview).FontSize(13).TextColor(color)
	})
	if b.Clicked() {
		a.toggleTabPreview(tab)
	}
}

// markdownPreviewShortcut is the shortcut that toggles the preview, as its
// tooltip shows it.
func (a *App) markdownPreviewShortcut() string {
	return a.shortcutDisplay(shortcutMarkdownPreview)
}

// openMarkdownLink follows a link clicked in a preview: headings scroll
// within it, web and mail addresses leave through the system, and files
// open in ZPad.
func (a *App) openMarkdownLink(doc *Document, raw string) {
	if strings.HasPrefix(raw, "#") {
		if doc.md != nil {
			anchor := strings.TrimPrefix(raw, "#")
			if decoded, err := url.PathUnescape(anchor); err == nil {
				anchor = decoded
			}
			doc.md.Anchor = anchor
			doc.md.AnchorVersion++
			for _, p := range []*Pane{&a.left, &a.right} {
				for _, tab := range p.tabs {
					if tab.doc == doc && tab.preview {
						tab.previewSyncEditorY = tab.state.ScrollY()
						tab.previewSyncInit = true
					}
				}
			}
			a.update()
		}
		return
	}
	if ui.SafeToOpen(raw) {
		if err := openExternal(raw); err != nil {
			a.SetErrorToast(locales.OpenLinkFailed(), err.Error())
		}
		return
	}
	if filepath.IsAbs(raw) {
		a.OpenPaths([]string{raw})
		return
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "" && u.Scheme != "file") {
		return
	}
	path := u.Path
	if path == "" {
		return
	}
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}
	if u.Scheme == "file" {
		if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:] // Windows: /C:/dir/file
		}
		path = filepath.FromSlash(path)
	} else {
		base := a.root
		if doc.Path != "" {
			base = filepath.Dir(doc.Path)
		}
		path = filepath.Join(base, filepath.FromSlash(path))
	}
	a.OpenPaths([]string{path})
}
