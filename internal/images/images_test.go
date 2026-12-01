package images

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestExtTakesOnlySupportedPictures(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"shot.png", ".png"},
		{"photo.JPG", ".jpg"},
		{"anim.gif", ".gif"},
		{"photo.webp", ".webp"},
		{"old.bmp", ".bmp"},
		{"drawing.svg", ""},
		{"notes.txt", ""},
		{"clip.MP4", ""},
	} {
		if got := Ext(tc.name); got != tc.want {
			t.Errorf("Ext(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPictureNamesUnsupportedPictures(t *testing.T) {
	for _, name := range []string{"a.png", "a.svg", "a.heic", "a.tiff"} {
		if !Picture(name) {
			t.Errorf("Picture(%q) = false", name)
		}
	}
	for _, name := range []string{"a.txt", "a.go", "noextension"} {
		if Picture(name) {
			t.Errorf("Picture(%q) = true", name)
		}
	}
}

func TestTarget(t *testing.T) {
	app := filepath.Join(t.TempDir(), "ZPad")
	doc := filepath.Join(t.TempDir(), "notes", "post.md")
	custom := filepath.Join(t.TempDir(), "pictures")

	for _, tc := range []struct {
		name     string
		store    Store
		docPath  string
		wantDir  string
		relative bool
	}{
		{"app", Store{AppDir: app, Mode: DirApp}, doc, filepath.Join(app, "images"), false},
		{"document", Store{AppDir: app, Mode: DirDocument}, doc, filepath.Join(filepath.Dir(doc), "images"), true},
		{"document unsaved", Store{AppDir: app, Mode: DirDocument}, "", filepath.Join(app, "images"), false},
		{"custom", Store{AppDir: app, Mode: DirCustom, Custom: custom}, doc, custom, false},
		{"custom empty", Store{AppDir: app, Mode: DirCustom}, doc, filepath.Join(app, "images"), false},
		{"unknown mode", Store{AppDir: app, Mode: "elsewhere"}, doc, filepath.Join(app, "images"), false},
	} {
		dir, relative := tc.store.Target(tc.docPath)
		if dir != tc.wantDir || relative != tc.relative {
			t.Errorf("%s: Target = %q relative=%v, want %q relative=%v",
				tc.name, dir, relative, tc.wantDir, tc.relative)
		}
	}
}

func TestEscape(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"images/a.png", "images/a.png"},
		{"/Users/me/Application Support/a.png", "/Users/me/Application%20Support/a.png"},
		{"/a(b)/c.png", "/a%28b%29/c.png"},
		{"/a#b.png", "/a%23b.png"},
		{"/a?b.png", "/a%3Fb.png"},
		{"/a%b.png", "/a%25b.png"},
		{"/a<b>.png", "/a%3Cb%3E.png"},
		{`C:\Users\me\a.png`, "C:%5CUsers%5Cme%5Ca.png"},
	} {
		if got := Escape(tc.in); got != tc.want {
			t.Errorf("Escape(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDestination(t *testing.T) {
	doc := filepath.Join("docs", "post.md")
	abs := filepath.Join("docs", "images", "a.png")
	if got, want := Destination(abs, filepath.Dir(doc), true), "images/a.png"; got != want {
		t.Fatalf("relative destination %q, want %q", got, want)
	}
	if got, want := Destination(abs, filepath.Dir(doc), false), filepath.ToSlash(abs); got != want {
		t.Fatalf("absolute destination %q, want %q", got, want)
	}
}

var imageNamePattern = regexp.MustCompile(`^\d{2}-\d{6}-[0-9a-f]{4}\.png$`)

// pinClock makes every save happen at at, so a test names the month and
// does not depend on the day it runs.
func pinClock(t *testing.T, at time.Time) {
	t.Helper()
	old := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = old })
}

// testTime is a December day: the folder says 2026/12 and the name 01.
var testTime = time.Date(2026, 12, 1, 15, 30, 12, 0, time.Local)

func TestSaveInZPadsFolder(t *testing.T) {
	app := t.TempDir()
	docDir := t.TempDir()
	doc := filepath.Join(docDir, "post.md")
	store := Store{AppDir: app, Mode: DirApp}
	pinClock(t, testTime)

	dest, path, err := store.Save(doc, []byte("PNGDATA"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(app, "images", "2026", "12"); filepath.Dir(path) != want {
		t.Fatalf("saved in %q, want %q", filepath.Dir(path), want)
	}
	if !imageNamePattern.MatchString(filepath.Base(path)) ||
		!strings.HasPrefix(filepath.Base(path), "01-153012-") {
		t.Fatalf("name %q does not look like a pasted picture", filepath.Base(path))
	}
	if want := Escape(filepath.ToSlash(path)); dest != want {
		t.Fatalf("destination %q, want %q", dest, want)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "PNGDATA" {
		t.Fatalf("saved %q", data)
	}
}

func TestSaveBesideTheDocument(t *testing.T) {
	app := t.TempDir()
	docDir := t.TempDir()
	doc := filepath.Join(docDir, "post.md")
	store := Store{AppDir: app, Mode: DirDocument}
	pinClock(t, testTime)

	dest, path, err := store.Save(doc, []byte("x"), ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	if got := filepath.Dir(path); got != filepath.Join(docDir, "images", "2026", "12") {
		t.Fatalf("saved in %q, want the document's folder", got)
	}
	if got, want := dest, "images/2026/12/"+filepath.Base(path); got != want {
		t.Fatalf("destination %q, want %q", got, want)
	}
	if !strings.HasSuffix(path, ".jpg") {
		t.Fatalf("saved %q without the picture's extension", path)
	}
}

func TestSaveCustomFolder(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "pics")
	store := Store{AppDir: t.TempDir(), Mode: DirCustom, Custom: custom}
	pinClock(t, testTime)
	dest, path, err := store.Save(filepath.Join(t.TempDir(), "post.md"), []byte("x"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	if got := filepath.Dir(path); got != filepath.Join(custom, "2026", "12") {
		t.Fatalf("saved in %q, want %q", got, filepath.Join(custom, "2026", "12"))
	}
	if !filepath.IsAbs(dest) && !strings.HasPrefix(dest, "/") {
		t.Fatalf("custom destination %q is not absolute", dest)
	}
}

// The month folder and the day in the name come from one reading of the
// clock: a save at the last moment of a month stays in that month.
func TestSaveAtTheMonthsLastMoment(t *testing.T) {
	pinClock(t, time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local))
	store := Store{AppDir: t.TempDir(), Mode: DirApp}
	_, path, err := store.Save(filepath.Join(t.TempDir(), "post.md"), []byte("x"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(store.AppDir, "images", "2026", "12"); filepath.Dir(path) != want {
		t.Fatalf("saved in %q, want %q", filepath.Dir(path), want)
	}
	if !strings.HasPrefix(filepath.Base(path), "31-235959-") {
		t.Fatalf("name %q, want the 31st at 23:59:59", filepath.Base(path))
	}
}

func TestSampleDestinationUsesTheMonth(t *testing.T) {
	pinClock(t, testTime)
	store := Store{AppDir: t.TempDir(), Mode: DirApp}
	dest := store.SampleDestination(filepath.Join(t.TempDir(), "post.md"))
	if !strings.Contains(dest, "/images/2026/12/01-120000-abcd.png") {
		t.Fatalf("sample destination %q", dest)
	}
}
