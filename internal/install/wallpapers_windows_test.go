//go:build windows

package install

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixture entries are directories when the name ends in "/" or is ".", and
// files holding their own name otherwise, except that "." is also tried as a
// file in the zip fixture.
func zipFixture(t *testing.T, names []string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(name, "/") {
			if _, err := w.Write([]byte(name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tarGzFixture(t *testing.T, names []string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range names {
		hdr := &tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(name))}
		if name == "." || strings.HasSuffix(name, "/") {
			hdr.Typeflag, hdr.Mode, hdr.Size = tar.TypeDir, 0o755, 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

var archiveFormats = []struct {
	name    string
	fixture func(*testing.T, []string) []byte
	extract func([]byte, string) error
}{
	{"zip", zipFixture, extractZip},
	{"tar.gz", tarGzFixture, extractTarGz},
}

func TestExtractArchiveAcceptsRootEntry(t *testing.T) {
	for _, format := range archiveFormats {
		for _, root := range []string{"./", "."} {
			t.Run(format.name+" "+root, func(t *testing.T) {
				target := t.TempDir()
				data := format.fixture(t, []string{root, "a.jpg", "dir/", "dir/sub/b.jpg"})
				if err := format.extract(data, target); err != nil {
					t.Fatalf("extract: %v", err)
				}
				for _, name := range []string{"a.jpg", "dir/sub/b.jpg"} {
					got, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(name)))
					if err != nil {
						t.Fatal(err)
					}
					if string(got) != name {
						t.Errorf("%s = %q, want %q", name, got, name)
					}
				}
			})
		}
	}
}

func TestExtractArchiveRejectsTraversal(t *testing.T) {
	for _, format := range archiveFormats {
		for _, name := range []string{"../evil", "a/../../evil", "../", "../out-sibling/evil"} {
			t.Run(format.name+" "+name, func(t *testing.T) {
				parent := t.TempDir()
				target := filepath.Join(parent, "out")
				if err := os.Mkdir(target, 0o755); err != nil {
					t.Fatal(err)
				}
				err := format.extract(format.fixture(t, []string{name}), target)
				if err == nil || !strings.Contains(err.Error(), "escape target directory") {
					t.Errorf("extract error = %v, want an escape rejection", err)
				}
				entries, err := os.ReadDir(parent)
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) != 1 {
					t.Errorf("written outside target: %v", entries)
				}
			})
		}
	}
}
