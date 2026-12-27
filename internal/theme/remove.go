// Package theme inspects and removes installed HyDE themes.
package theme

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Paths holds the base directories HyDE works with.
type Paths struct {
	Home       string
	ConfigHome string
	DataHome   string
	StateHome  string
}

func (p Paths) themesDir() string { return filepath.Join(p.ConfigHome, "hyde", "themes") }
func (p Paths) gtkDir() string    { return filepath.Join(p.DataHome, "themes") }
func (p Paths) iconsDir() string  { return filepath.Join(p.DataHome, "icons") }

// Kept is an asset of the theme that must stay installed.
type Kept struct {
	Path   string
	Reason string
}

// Plan lists what removing a theme touches.
type Plan struct {
	Theme  string
	Dir    string
	Assets []string
	Kept   []Kept
	// links maps an asset to the ~/.themes symlink that points to it.
	links map[string]string
}

// protected assets are HyDE's own defaults or are expected by the desktop.
var protected = []string{
	"Adwaita",
	"Bibata-Modern-Ice",
	"Tela-circle-dracula",
	"Wallbash-Gtk",
	"Wallbash-Icon",
	"default",
	"hicolor",
}

var (
	activeRe    = regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?HYDE_THEME=(.*)$`)
	variableRe  = regexp.MustCompile(`(?m)^[ \t]*\$(GTK|ICON|CURSOR)[-_]THEME[ \t]*=(.*)$`)
	gsettingsRe = regexp.MustCompile(`(?m)^[ \t]*exec[ \t]*=[ \t]*gsettings[ \t]+set[ \t]+org\.gnome\.desktop\.interface[ \t]+(gtk|icon|cursor)-theme[ \t]+["']([^"'\n]+)["']`)
	inheritsRe  = regexp.MustCompile(`(?m)^[ \t]*Inherits[ \t]*=(.*)$`)
)

// List returns the installed themes. Like HyDE, it only considers real
// directories, not symlinks.
func List(p Paths) ([]string, error) {
	entries, err := os.ReadDir(p.themesDir())
	if err != nil {
		return nil, fmt.Errorf("failed to list themes: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// Active returns the theme HyDE has set. HyDE sources staterc and then config,
// so the last assignment wins.
func Active(p Paths) (string, error) {
	active := ""
	for _, name := range []string{"staterc", "config"} {
		text, err := readOptional(filepath.Join(p.StateHome, "hyde", name))
		if err != nil {
			return "", err
		}
		for _, match := range activeRe.FindAllStringSubmatch(text, -1) {
			active = shellValue(match[1])
		}
	}
	if active == "" || strings.Contains(active, "$") {
		return "", errors.New("failed to detect the active theme, set one first with: hydectl theme set <theme name>")
	}
	return active, nil
}

// NewPlan checks that the theme can be removed and works out what to remove.
// It changes nothing on disk.
func NewPlan(p Paths, name string, purge bool) (*Plan, error) {
	installed, err := List(p)
	if err != nil {
		return nil, err
	}
	// An exact match against the directory listing also rejects empty names
	// and paths such as "../foo".
	if !slices.Contains(installed, name) {
		return nil, fmt.Errorf("theme %q is not installed, installed themes: %s", name, strings.Join(installed, ", "))
	}
	active, err := Active(p)
	if err != nil {
		return nil, err
	}
	if name == active {
		return nil, fmt.Errorf("theme %q is active, switch to another one first with: hydectl theme set <theme name>", name)
	}

	plan := &Plan{
		Theme: name,
		Dir:   filepath.Join(p.themesDir(), name),
		links: map[string]string{},
	}
	if purge {
		if err := plan.addAssets(p, installed); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

// Apply permanently deletes everything in the plan. Assets are left alone when
// the theme itself could not be removed.
func (plan *Plan) Apply() error {
	if err := os.RemoveAll(plan.Dir); err != nil {
		return fmt.Errorf("failed to remove theme: %w", err)
	}
	var errs []error
	for _, asset := range plan.Assets {
		if err := os.RemoveAll(asset); err != nil {
			errs = append(errs, fmt.Errorf("failed to remove asset: %w", err))
			continue
		}
		if link, ok := plan.links[asset]; ok {
			if err := os.Remove(link); err != nil {
				errs = append(errs, fmt.Errorf("failed to remove link: %w", err))
			}
		}
	}
	return errors.Join(errs...)
}

func (plan *Plan) addAssets(p Paths, installed []string) error {
	text, err := os.ReadFile(filepath.Join(plan.Dir, "hypr.theme"))
	if err != nil {
		return fmt.Errorf("failed to read the assets of the theme: %w", err)
	}
	inUse, err := usageTexts(p, plan.Theme, installed)
	if err != nil {
		return err
	}

	names := assetNames(string(text))
	candidates := []string{}
	for _, kind := range []string{"gtk", "icon", "cursor"} {
		name := names[kind]
		// The value comes from a downloaded theme: never let it leave the
		// asset directory. Unresolved variables are skipped as well.
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/$\x00") {
			continue
		}
		dir := p.iconsDir()
		if kind == "gtk" {
			dir = p.gtkDir()
		}
		path := filepath.Join(dir, name)
		if !slices.Contains(candidates, path) {
			candidates = append(candidates, path)
		}
	}

	for _, path := range candidates {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		reason, err := keepReason(p, path, info, inUse)
		if err != nil {
			return err
		}
		if reason != "" {
			plan.Kept = append(plan.Kept, Kept{Path: path, Reason: reason})
			continue
		}
		plan.Assets = append(plan.Assets, path)

		// theme.switch.sh links GTK themes into ~/.themes.
		link := filepath.Join(p.Home, ".themes", filepath.Base(path))
		if dest, err := os.Readlink(link); err == nil && dest == path {
			plan.links[path] = link
		}
	}
	return nil
}

// keepReason says why an asset must stay, or returns "" when it can go.
func keepReason(p Paths, path string, info os.FileInfo, inUse map[string]string) (string, error) {
	name := filepath.Base(path)
	if slices.Contains(protected, name) {
		return "HyDE or system default", nil
	}
	if !info.IsDir() {
		return "not a regular directory", nil
	}
	for source, text := range inUse {
		if containsName(text, name) {
			return "used by " + source, nil
		}
	}
	if filepath.Dir(path) == p.iconsDir() {
		heir, err := inheritedBy(p, path)
		if err != nil {
			return "", err
		}
		if heir != "" {
			return "base for icon theme " + heir, nil
		}
	}
	if linkedFrom(filepath.Dir(path), path, 3) {
		return "other assets link to it", nil
	}
	return "", nil
}

// usageTexts returns the files that can reference an asset, keyed by a label
// for the user: every other theme and the settings currently applied.
func usageTexts(p Paths, theme string, installed []string) (map[string]string, error) {
	files := map[string]string{
		"the GTK settings":        filepath.Join(p.ConfigHome, "gtk-3.0", "settings.ini"),
		"the Hyprland user state": filepath.Join(p.StateHome, "hyde", "hyprland.conf"),
	}
	for _, other := range installed {
		if other != theme {
			files[fmt.Sprintf("theme %q", other)] = filepath.Join(p.themesDir(), other, "hypr.theme")
		}
	}
	texts := map[string]string{}
	for label, file := range files {
		text, err := readOptional(file)
		if err != nil {
			return nil, err
		}
		texts[label] = text
	}
	return texts, nil
}

// assetNames reads the GTK, icon and cursor names out of a hypr.theme, the way
// theme.patch.sh does: variables first, gsettings lines as a fallback.
func assetNames(text string) map[string]string {
	names := map[string]string{}
	for _, match := range gsettingsRe.FindAllStringSubmatch(text, -1) {
		names[match[1]] = strings.TrimSpace(match[2])
	}
	for _, match := range variableRe.FindAllStringSubmatch(text, -1) {
		value, _, _ := strings.Cut(match[2], " #")
		if value = strings.Trim(strings.TrimSpace(value), `"'`); value != "" {
			names[strings.ToLower(match[1])] = value
		}
	}
	return names
}

// inheritedBy returns an icon theme that inherits from the one at path.
func inheritedBy(p Paths, path string) (string, error) {
	for _, dir := range []string{p.iconsDir(), filepath.Join(p.Home, ".icons")} {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		for _, entry := range entries {
			if filepath.Join(dir, entry.Name()) == path || (!entry.IsDir() && entry.Type()&os.ModeSymlink == 0) {
				continue
			}
			text, err := readOptional(filepath.Join(dir, entry.Name(), "index.theme"))
			if err != nil {
				return "", err
			}
			for _, match := range inheritsRe.FindAllStringSubmatch(text, -1) {
				for _, parent := range strings.Split(match[1], ",") {
					if strings.TrimSpace(parent) == filepath.Base(path) {
						return entry.Name(), nil
					}
				}
			}
		}
	}
	return "", nil
}

// linkedFrom reports whether a symlink below dir points into target. Icon
// packs share files between variants this way. A directory that cannot be read
// counts as a link, since the opposite cannot be shown.
func linkedFrom(dir, target string, depth int) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if path == target {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			dest, err := os.Readlink(path)
			if err != nil {
				return true
			}
			if !filepath.IsAbs(dest) {
				dest = filepath.Join(dir, dest)
			}
			dest = filepath.Clean(dest)
			if dest == target || strings.HasPrefix(dest, target+"/") {
				return true
			}
		} else if entry.IsDir() && depth > 1 && linkedFrom(path, target, depth-1) {
			return true
		}
	}
	return false
}

// containsName reports whether text has name as a whole word, so that
// "Gruvbox" does not match "Gruvbox-Retro".
func containsName(text, name string) bool {
	isNameByte := func(b byte) bool {
		return b == '-' || b == '_' || b == '.' || b >= 0x80 ||
			(b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
	}
	for start := 0; ; {
		i := strings.Index(text[start:], name)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(name)
		if (i == 0 || !isNameByte(text[i-1])) && (end == len(text) || !isNameByte(text[end])) {
			return true
		}
		start = i + 1
	}
}

// shellValue extracts the value of a simple shell assignment.
func shellValue(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if quote := raw[0]; quote == '"' || quote == '\'' {
		value, _, _ := strings.Cut(raw[1:], string(quote))
		return value
	}
	if i := strings.IndexAny(raw, " \t;#"); i >= 0 {
		raw = raw[:i]
	}
	return raw
}

func readOptional(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}
