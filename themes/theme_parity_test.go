package themes_test

import (
	"reflect"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
)

// unsetIn returns the paths, under path, of the fields set in a but not in
// b, through the widget package's structs.
func unsetIn(a, b reflect.Value, path string) []string {
	widgetPkg := reflect.TypeFor[widget.Theme]().PkgPath()
	if a.Kind() == reflect.Pointer || a.Kind() == reflect.Interface || a.Kind() == reflect.Func {
		if a.IsNil() {
			return nil
		}
		if b.IsNil() {
			return []string{path}
		}
		if a.Kind() != reflect.Pointer || a.Elem().Kind() != reflect.Struct || a.Elem().Type().PkgPath() != widgetPkg {
			return nil
		}
		a, b = a.Elem(), b.Elem()
	}
	if a.Kind() != reflect.Struct {
		return nil
	}
	var unset []string
	for i := range a.NumField() {
		if a.Type().Field(i).IsExported() {
			unset = append(unset, unsetIn(a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name)...)
		}
	}
	return unset
}

// The basic dark and light themes are one theme in two palettes: whatever
// one sets, the other sets too, so no widget looks themed in one and not in
// the other.
func TestThemes_DarkAndLightSetTheSame(t *testing.T) {
	dark, light := reflect.ValueOf(themes.GetBasicDarkTheme()), reflect.ValueOf(themes.GetBasicLightTheme())
	for _, p := range unsetIn(dark, light, "Theme") {
		t.Errorf("%s: set in the dark theme, not in the light one", p)
	}
	for _, p := range unsetIn(light, dark, "Theme") {
		t.Errorf("%s: set in the light theme, not in the dark one", p)
	}
}
