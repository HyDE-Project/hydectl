package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, dest, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, link); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// setup creates an active theme "Active One" and a removable theme "Old Theme",
// each with its own assets.
func setup(t *testing.T) Paths {
	t.Helper()
	home := t.TempDir()
	p := Paths{
		Home:       home,
		ConfigHome: filepath.Join(home, ".config"),
		DataHome:   filepath.Join(home, ".local/share"),
		StateHome:  filepath.Join(home, ".local/state"),
	}
	write(t, filepath.Join(p.StateHome, "hyde/staterc"), "HYDE_THEME=\"Active One\"\n")
	write(t, filepath.Join(p.themesDir(), "Active One/hypr.theme"),
		"$GTK_THEME = Active-Gtk\n$ICON_THEME = Active-Icon\n$CURSOR_THEME = Active-Cursor\n")
	write(t, filepath.Join(p.themesDir(), "Old Theme/hypr.theme"),
		"$GTK_THEME = Old-Gtk\n$ICON-THEME=Old-Icon # comment\nexec = gsettings set org.gnome.desktop.interface cursor-theme 'Old-Cursor'\n")
	for _, name := range []string{"Active-Gtk", "Old-Gtk"} {
		write(t, filepath.Join(p.gtkDir(), name, "index.theme"), "")
	}
	for _, name := range []string{"Active-Icon", "Active-Cursor", "Old-Icon", "Old-Cursor"} {
		write(t, filepath.Join(p.iconsDir(), name, "index.theme"), "[Icon Theme]\nInherits=hicolor\n")
	}
	return p
}

func TestNewPlanRejects(t *testing.T) {
	p := setup(t)
	symlink(t, filepath.Join(p.themesDir(), "Old Theme"), filepath.Join(p.themesDir(), "Linked"))
	for _, name := range []string{"", ".", "..", "../themes/Old Theme", "Old Theme/", "Missing", "Linked", "Active One"} {
		if _, err := NewPlan(p, name, false); err == nil {
			t.Errorf("NewPlan(%q) succeeded, want an error", name)
		}
	}
}

func TestNewPlanNeedsKnownActiveTheme(t *testing.T) {
	p := setup(t)
	write(t, filepath.Join(p.StateHome, "hyde/staterc"), "")
	if _, err := NewPlan(p, "Old Theme", false); err == nil {
		t.Error("NewPlan succeeded without a known active theme")
	}
}

func TestActiveConfigOverridesStaterc(t *testing.T) {
	p := setup(t)
	write(t, filepath.Join(p.StateHome, "hyde/config"), "export HYDE_THEME='Old Theme' # mine\n")
	if active, err := Active(p); err != nil || active != "Old Theme" {
		t.Errorf("Active() = %q, %v", active, err)
	}
}

func TestRemoveKeepsAssetsWithoutPurge(t *testing.T) {
	p := setup(t)
	plan, err := NewPlan(p, "Old Theme", false)
	if err != nil {
		t.Fatal(err)
	}
	if !exists(plan.Dir) {
		t.Fatal("NewPlan removed the theme")
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if exists(plan.Dir) {
		t.Error("theme is still there")
	}
	if !exists(filepath.Join(p.themesDir(), "Active One")) || !exists(filepath.Join(p.gtkDir(), "Old-Gtk")) {
		t.Error("removed more than the theme")
	}
}

func TestPurgeRemovesOnlyOwnAssets(t *testing.T) {
	p := setup(t)
	link := filepath.Join(p.Home, ".themes/Old-Gtk")
	symlink(t, filepath.Join(p.gtkDir(), "Old-Gtk"), link)
	plan, err := NewPlan(p, "Old Theme", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(p.gtkDir(), "Old-Gtk"), filepath.Join(p.iconsDir(), "Old-Icon"),
		filepath.Join(p.iconsDir(), "Old-Cursor"), link,
	} {
		if exists(path) {
			t.Errorf("%s is still there", path)
		}
	}
	for _, path := range []string{
		filepath.Join(p.gtkDir(), "Active-Gtk"), filepath.Join(p.iconsDir(), "Active-Icon"),
		filepath.Join(p.iconsDir(), "Active-Cursor"),
	} {
		if !exists(path) {
			t.Errorf("%s was removed", path)
		}
	}
}

func TestPurgeKeepsSharedAssets(t *testing.T) {
	tests := map[string]struct {
		asset   string
		prepare func(t *testing.T, p Paths)
	}{
		"used by another theme": {"icons/Old-Icon", func(t *testing.T, p Paths) {
			write(t, filepath.Join(p.themesDir(), "Third/hypr.theme"), "$ICON_THEME=Old-Icon\n")
		}},
		"used by the GTK settings": {"themes/Old-Gtk", func(t *testing.T, p Paths) {
			write(t, filepath.Join(p.ConfigHome, "gtk-3.0/settings.ini"), "gtk-theme-name=Old-Gtk\n")
		}},
		"inherited": {"icons/Old-Icon", func(t *testing.T, p Paths) {
			write(t, filepath.Join(p.iconsDir(), "Child/index.theme"), "Inherits=hicolor, Old-Icon\n")
		}},
		"inherited from ~/.icons": {"icons/Old-Cursor", func(t *testing.T, p Paths) {
			write(t, filepath.Join(p.Home, ".icons/default/index.theme"), "Inherits=Old-Cursor\n")
		}},
		"linked": {"icons/Old-Icon", func(t *testing.T, p Paths) {
			symlink(t, "../../Old-Icon/16/apps", filepath.Join(p.iconsDir(), "Variant/16/apps"))
		}},
		"protected": {"themes/Wallbash-Gtk", func(t *testing.T, p Paths) {
			write(t, filepath.Join(p.themesDir(), "Old Theme/hypr.theme"), "$GTK_THEME=Wallbash-Gtk\n")
			write(t, filepath.Join(p.gtkDir(), "Wallbash-Gtk/index.theme"), "")
		}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			p := setup(t)
			test.prepare(t, p)
			plan, err := NewPlan(p, "Old Theme", true)
			if err != nil {
				t.Fatal(err)
			}
			asset := filepath.Join(p.DataHome, test.asset)
			if len(plan.Kept) != 1 || plan.Kept[0].Path != asset {
				t.Errorf("Kept = %v, want only %s", plan.Kept, asset)
			}
			if err := plan.Apply(); err != nil {
				t.Fatal(err)
			}
			if !exists(asset) {
				t.Errorf("%s was removed", asset)
			}
		})
	}
}

func TestPurgeIgnoresNamesOutsideAssetDir(t *testing.T) {
	p := setup(t)
	write(t, filepath.Join(p.themesDir(), "Old Theme/hypr.theme"),
		"$GTK_THEME=../../../.config\n$ICON_THEME=..\n$CURSOR_THEME=$OTHER\n")
	plan, err := NewPlan(p, "Old Theme", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Assets) != 0 {
		t.Errorf("Assets = %v, want none", plan.Assets)
	}
}

func TestApplyKeepsAssetsWhenThemeFails(t *testing.T) {
	p := setup(t)
	plan, err := NewPlan(p, "Old Theme", true)
	if err != nil {
		t.Fatal(err)
	}
	// A read-only parent makes the removal of the theme fail.
	if err := os.Chmod(p.themesDir(), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(p.themesDir(), 0o755) })
	if err := plan.Apply(); err == nil {
		t.Error("Apply succeeded, want an error")
	}
	if !exists(filepath.Join(p.gtkDir(), "Old-Gtk")) {
		t.Error("asset was removed although the theme was not")
	}
}

func TestContainsName(t *testing.T) {
	for _, test := range []struct {
		text string
		want bool
	}{
		{"$GTK_THEME=Gruvbox\n", true},
		{"$GTK_THEME=Gruvbox-Retro\n", false},
		{"Gruvbox-Retro 'Gruvbox'", true},
		{"", false},
	} {
		if got := containsName(test.text, "Gruvbox"); got != test.want {
			t.Errorf("containsName(%q) = %v", test.text, got)
		}
	}
}
