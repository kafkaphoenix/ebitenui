package widgetcatalog_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
)

// writePackage writes files, by name, into a new directory and returns it.
func writePackage(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Missing tells of a type made but covered nowhere, and of a name covered
// or given a reason that nothing makes, or covered and given a reason both.
// A type is made by a NewX function returning one pointer to an exported
// X, in the package's files, its tests aside.
func TestMissing(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"p.go": `package p

type Made struct{}
type Covered struct{}
type Widget struct{} // given a reason
type Insets struct{} // given a reason, and covered
type Valued struct{}
type hidden struct{}

func NewMade() *Made               { return nil }
func NewCovered() *Covered         { return nil }
func NewWidget() *Widget           { return nil }
func NewInsets() *Insets           { return nil }
func NewValued() Valued            { return Valued{} } // no pointer
func NewHidden() *hidden           { return nil }      // unexported
func NewTwo() (*Valued, error)     { return nil, nil } // two results
func (Made) NewCopy() *Valued      { return nil }      // a method
func NewNothing()                  {}
func NewQualified() *os.File       { return nil } // another package's
`,
		"p_test.go": "package p\n\ntype Tested struct{}\n\nfunc NewTested() *Tested { return nil }\n",
		"notes.txt": "not Go",
	})
	missing, stale, err := widgetcatalog.Missing(dir, map[string]bool{"Covered": true, "Insets": true, "Gone": true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(missing, []string{"Made"}) {
		t.Errorf("missing %v, want [Made]", missing)
	}
	want := []string{"AnchorLayout", "Caret", "Gone", "GridLayout", "Insets", "RowLayout", "StackedLayout", "TabBookTab"}
	if !slices.Equal(stale, want) {
		t.Errorf("stale %v, want %v", stale, want)
	}
}

// A package Missing can't read, or a file it can't parse, is an error.
func TestMissing_Unreadable(t *testing.T) {
	for name, dir := range map[string]string{
		"no package":   filepath.Join(t.TempDir(), "none"),
		"not parsable": writePackage(t, map[string]string{"p.go": "package p\n\nfunc {"}),
	} {
		if _, _, err := widgetcatalog.Missing(dir, nil); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
