package shell

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The PSFileIcons module is embedded into every binary, written to the user's
// PowerShell module directory by `shell enable` on Windows, and imported at
// every PowerShell start. PSFileIcons.dll is compiled code, so a pull request
// that replaces it shows only "Binary files differ". internal/install holds its
// embedded resources to a manifest for the same reason (tuna-os/bluefin-cli#258);
// this test does the same for the module (tuna-os/bluefin-cli#487).

const (
	psFileIconsDir          = "resources/psfileicons"
	psFileIconsManifest     = "PROVENANCE.json"
	psFileIconsSourceDir    = "../../tools/psfileicons"
	psFileIconsDigestPrefix = "sha256:"
)

type psFileIconsProvenance struct {
	Resources map[string]struct {
		SourceRepo   string `json:"source_repo"`
		SourceCommit string `json:"source_commit"`
		SourcePath   string `json:"source_path"`
		Derivation   string `json:"derivation,omitempty"`
		SHA256       string `json:"sha256"`
	} `json:"resources"`
}

func TestPSFileIconsMatchesProvenance(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(psFileIconsDir, psFileIconsManifest))
	if err != nil {
		t.Fatalf("reading %s: %v", psFileIconsManifest, err)
	}
	var manifest psFileIconsProvenance
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parsing %s: %v", psFileIconsManifest, err)
	}
	if len(manifest.Resources) == 0 {
		t.Fatalf("%s lists no resources", psFileIconsManifest)
	}

	entries, err := os.ReadDir(psFileIconsDir)
	if err != nil {
		t.Fatalf("reading %s: %v", psFileIconsDir, err)
	}

	present := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if name == psFileIconsManifest {
			continue
		}
		if e.IsDir() {
			t.Errorf("%s is a directory; the manifest covers files directly under %s only", name, psFileIconsDir)
			continue
		}
		present[name] = true

		entry, ok := manifest.Resources[name]
		if !ok {
			t.Errorf("%s is in %s but has no %s entry", name, psFileIconsDir, psFileIconsManifest)
			continue
		}
		if entry.SourceRepo == "" {
			t.Errorf("%s: source_repo is empty", name)
		}
		if entry.SourceCommit == "" {
			t.Errorf("%s: source_commit is empty", name)
		}
		if entry.SourcePath == "" {
			t.Errorf("%s: source_path is empty", name)
		}
		if !strings.HasPrefix(entry.SHA256, psFileIconsDigestPrefix) || len(entry.SHA256) != len(psFileIconsDigestPrefix)+64 {
			t.Errorf("%s: sha256 %q is not a sha256: digest", name, entry.SHA256)
		}

		content, err := os.ReadFile(filepath.Join(psFileIconsDir, name))
		if err != nil {
			t.Errorf("reading %s: %v", name, err)
			continue
		}
		sum := sha256.Sum256(content)
		got := psFileIconsDigestPrefix + hex.EncodeToString(sum[:])
		if got == entry.SHA256 {
			continue
		}

		normalized := sha256.Sum256(bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n")))
		if psFileIconsDigestPrefix+hex.EncodeToString(normalized[:]) == entry.SHA256 {
			t.Errorf("%s matches its recorded digest only after CRLF->LF normalization — "+
				"git rewrote its line endings at checkout; .gitattributes must keep this path -text", name)
			continue
		}

		t.Errorf("%s has digest %s, but %s records %s", name, got, psFileIconsManifest, entry.SHA256)
	}

	for name := range manifest.Resources {
		if !present[name] {
			t.Errorf("%s lists %s, which is not in %s", psFileIconsManifest, name, psFileIconsDir)
		}
	}
}

func TestPSFileIconsSourcePresent(t *testing.T) {
	for _, name := range []string{"PSFileIcons.csproj", "IconMap.cs", "LICENSE"} {
		path := filepath.Join(psFileIconsSourceDir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected PSFileIcons source file %s: %v", path, err)
			continue
		}
		if info.IsDir() || info.Size() == 0 {
			t.Errorf("expected non-empty PSFileIcons source file %s", path)
		}
	}
}
