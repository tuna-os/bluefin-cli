package install

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The curated bundles are documented by hand in docs/, while update-resources
// refreshes their Brewfiles. These tests make the normal test job the gate:
// adding, removing, or renaming a brew/cask/flatpak entry without updating the
// matching page fails here. The entry names are compared after stripping tap
// prefixes, punctuation, and case, so the pages can use the display name
// ("Headlamp", "PDF Metadata Editor") instead of the full Flatpak ID.
type bundleDocPage struct {
	path    string
	heading string // empty means the whole page
}

var bundleDocPages = map[string][]bundleDocPage{
	"ai":               {{path: "docs/ai.md"}},
	"cli":              {{path: "docs/tools.md", heading: "### CLI Essentials (`cli`)"}},
	"cncf":             {{path: "docs/cncf.md"}},
	"experimental-ide": {{path: "docs/tools.md", heading: "### Experimental IDE (`experimental-ide`)"}},
	"fonts":            {{path: "docs/tools.md", heading: "### Fonts (`fonts`)"}},
	"full-desktop":     {{path: "docs/gnome.md"}},
	"ide":              {{path: "docs/tools.md", heading: "### IDE Tools (`ide`)"}},
	"k8s":              {{path: "docs/tools.md", heading: "### Kubernetes Tools (`k8s`)"}},
}

func TestBundleDocsMatchEmbeddedBrewfiles(t *testing.T) {
	names := make([]string, 0, len(bundles))
	for name := range bundles {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			pages, ok := bundleDocPages[name]
			if !ok {
				t.Fatalf("bundle %q has no documentation page mapping; add one to bundleDocPages", name)
			}

			actual := make(map[string]string)
			for _, page := range pages {
				for key, raw := range readBundleDocEntries(t, page) {
					if previous, exists := actual[key]; exists && previous != raw {
						t.Fatalf("%s: %q and %q both reduce to %q; use distinct names", page.path, previous, raw, key)
					}
					actual[key] = raw
				}
			}

			used := make(map[string]bool)
			for _, entry := range readBundleEntries(t, bundles[name].File) {
				if key := findBundleDocEntry(entry, actual, used); key != "" {
					used[key] = true
					continue
				}
				t.Errorf("%s (%s): %s %q is missing from %s",
					name, bundles[name].File, entry.kind, entry.id, bundleDocPagePaths(pages))
			}

			for key, raw := range actual {
				if used[key] {
					continue
				}
				t.Errorf("%s (%s): %s lists %q, which is not a %s entry; remove it or update bundleDocPages",
					name, bundles[name].File, bundleDocPagePaths(pages), raw, bundles[name].File)
			}
		})
	}
}

func TestBundleDocPagesCoverEveryBundle(t *testing.T) {
	for name := range bundles {
		if _, ok := bundleDocPages[name]; !ok {
			t.Errorf("bundle %q has no documentation page mapping", name)
		}
	}
	for name := range bundleDocPages {
		if _, ok := bundles[name]; !ok {
			t.Errorf("bundleDocPages has %q, which is not a curated bundle", name)
		}
	}
}

type brewfileEntry struct {
	kind string
	id   string
}

func readBundleEntries(t *testing.T, file string) []brewfileEntry {
	t.Helper()
	data, err := EmbeddedBrewfiles.ReadFile("resources/brewfiles/" + file)
	if err != nil {
		t.Fatalf("reading embedded %s: %v", file, err)
	}

	var entries []brewfileEntry
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		switch fields[0] {
		case "brew", "cask", "flatpak":
		default:
			continue
		}
		id := extractQuotedName(line)
		if id == "" {
			t.Fatalf("%s: cannot parse %s entry %q", file, fields[0], line)
		}
		entries = append(entries, brewfileEntry{kind: fields[0], id: id})
	}
	if len(entries) == 0 {
		t.Fatalf("%s contains no brew, cask, or flatpak entries", file)
	}
	return entries
}

var (
	markdownLinkRE = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	inlineCodeRE   = regexp.MustCompile("`([^`]+)`")
	listItemRE     = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
)

func readBundleDocEntries(t *testing.T, page bundleDocPage) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(page.path)))
	if err != nil {
		t.Fatalf("reading %s: %v", page.path, err)
	}

	lines := strings.Split(string(data), "\n")
	if page.heading != "" {
		lines = markdownSection(t, lines, page)
	}

	entries := make(map[string]string)
	for _, line := range lines {
		match := listItemRE.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		item := match[1]
		var names []string
		for _, re := range []*regexp.Regexp{markdownLinkRE, inlineCodeRE} {
			for _, found := range re.FindAllStringSubmatch(item, -1) {
				names = append(names, found[1])
			}
		}
		for _, raw := range names {
			key := normalizeBundleDocName(raw)
			if key == "" {
				continue
			}
			if previous, exists := entries[key]; exists && previous != raw {
				t.Fatalf("%s: %q and %q both reduce to %q; use distinct names", page.path, previous, raw, key)
			}
			entries[key] = raw
		}
	}
	return entries
}

func markdownSection(t *testing.T, lines []string, page bundleDocPage) []string {
	t.Helper()
	want := strings.TrimSpace(page.heading)
	level := len(want) - len(strings.TrimLeft(want, "#"))
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == want {
			start = i + 1
			break
		}
	}
	if start == -1 {
		t.Fatalf("%s: heading %q not found", page.path, page.heading)
	}

	end := len(lines)
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(trimmed, "#") {
			continue
		}
		n := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
		if n <= level {
			end = i
			break
		}
	}
	return lines[start:end]
}

func findBundleDocEntry(entry brewfileEntry, actual map[string]string, used map[string]bool) string {
	shortName := entry.id
	if i := strings.LastIndex(shortName, "/"); i >= 0 {
		shortName = shortName[i+1:]
	}
	candidates := []string{normalizeBundleDocName(entry.id), normalizeBundleDocName(shortName)}
	// Flatpak IDs are reverse-DNS names. The pages use the last component
	// as the display name (io.kinvolk.Headlamp → Headlamp).
	if entry.kind == "flatpak" {
		if i := strings.LastIndex(shortName, "."); i >= 0 {
			candidates = append(candidates, normalizeBundleDocName(shortName[i+1:]))
		}
	}
	for _, candidate := range candidates {
		if candidate == "" || used[candidate] {
			continue
		}
		if _, ok := actual[candidate]; ok {
			return candidate
		}
	}
	return ""
}

func normalizeBundleDocName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func bundleDocPagePaths(pages []bundleDocPage) string {
	paths := make([]string, 0, len(pages))
	for _, page := range pages {
		if page.heading != "" {
			paths = append(paths, fmt.Sprintf("%s (%s)", page.path, page.heading))
			continue
		}
		paths = append(paths, page.path)
	}
	return strings.Join(paths, ", ")
}
