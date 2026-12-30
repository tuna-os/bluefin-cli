package install

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

// checkParsedPackages asserts what every package-list parser guarantees,
// whatever it was fed: each package has an ID and the expected kind, and text
// is never cut in the middle of a character.
func checkParsedPackages(t *testing.T, raw string, pkgs []Package, kinds ...string) {
	t.Helper()
	validInput := utf8.ValidString(raw)
	for _, pkg := range pkgs {
		if pkg.ID == "" {
			t.Fatalf("package with an empty ID: %+v", pkg)
		}
		known := false
		for _, kind := range kinds {
			known = known || pkg.Kind == kind
		}
		if !known {
			t.Fatalf("package kind %q, want one of %v", pkg.Kind, kinds)
		}
		if validInput && (!utf8.ValidString(pkg.ID) || !utf8.ValidString(pkg.Name)) {
			t.Fatalf("valid UTF-8 input produced a mangled package: name %q, ID %q", pkg.Name, pkg.ID)
		}
	}
}

func FuzzParseBrewfile(f *testing.F) {
	f.Add([]byte("tap \"ublue-os/tap\"\n# comment\nbrew \"ripgrep\"\ncask \"ublue-os/tap/wallpapers\", args: { x: 1 }\n"))
	f.Add([]byte("winget \"Git.Git\"\r\nscoop \"fd\"\r\nchoco \"bat\"\r\nflatpak \"org.gnome.Boxes\""))
	f.Add([]byte("brew \"unterminated\nbrew \"\"\nbrew \"tap/\"\nbrew \"日本語\""))
	f.Add([]byte("tap 'ublue-os/tap'\nbrew 'jq'\ncask 'firefox' # \"quoted\"\nbrew 'a/b/c', args: [\"HEAD\"]\n"))
	f.Add([]byte("brew 'unterminated\nbrew ''\nbrew 'mismatched\"\n"))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		pkgs, err := parseBrewfileBytes(data)
		if err != nil {
			t.Fatalf("parsing in-memory data failed: %v", err)
		}
		checkParsedPackages(t, string(data), pkgs, "brew", "cask", "winget", "scoop", "choco")

		again, err := parseBrewfileBytes(data)
		if err != nil {
			t.Fatalf("second parse failed: %v", err)
		}
		if !reflect.DeepEqual(pkgs, again) {
			t.Fatalf("parsing is not deterministic:\nfirst:  %+v\nsecond: %+v", pkgs, again)
		}
	})
}

func FuzzParseWingetSearch(f *testing.F) {
	f.Add("Name                Id                          Version  Source\n" +
		"---------------------------------------------------------------\n" +
		"Visual Studio Code  Microsoft.VisualStudioCode  1.90.0   winget\n")
	f.Add("Name      Id       Version\r\n--------------------------\r\n微信输入法 Tencent.WeType 1.0\r\n")
	f.Add("Name   Id   Version\nLongn… A.B  1.0\nCafe\u0301   C.D  2.0\n")
	f.Add("Name Id\nx y\n")
	f.Add("No package found matching input criteria.\n")

	f.Fuzz(func(t *testing.T, raw string) {
		checkParsedPackages(t, raw, parseWingetSearch(raw), "winget")
	})
}

func FuzzParseScoopSearch(f *testing.F) {
	f.Add("Results from local buckets...\n\nName     Version  Source Binaries\n----     -------  ------ --------\nripgrep  14.1.0   main\n")
	f.Add("Name\r\n----\r\n\r\n日本語 1.0 extras\r\n")
	f.Add("WARN  No matches found.\n")

	f.Fuzz(func(t *testing.T, raw string) {
		checkParsedPackages(t, raw, parseScoopSearch(raw), "scoop")
	})
}

func FuzzParseChocoSearch(f *testing.F) {
	f.Add("ripgrep|14.1.0\r\nrg-fzf|1.0.0\r\n")
	f.Add("|1.0\nname|\n | \na|b|c\nno separator\n")
	f.Add("日本語|1.0")

	f.Fuzz(func(t *testing.T, raw string) {
		checkParsedPackages(t, raw, parseChocoSearch(raw), "choco")
	})
}

func FuzzParseBrewSearch(f *testing.F) {
	f.Add("==> Formulae\nripgrep\nripgrep-all\n\n")
	f.Add("Error: No formulae found\n")
	f.Add("homebrew/core/日本語\r\n\t\n")

	f.Fuzz(func(t *testing.T, raw string) {
		checkParsedPackages(t, raw, parseBrewSearch(raw, "brew"), "brew")
		checkParsedPackages(t, raw, parseBrewSearch(raw, "cask"), "cask")
	})
}
