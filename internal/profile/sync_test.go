package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tuna-os/bluefin-cli/internal/config"
)

type fakeSyncClient struct {
	created  []byte
	updated  []byte
	updateID string
	fetched  []byte
	fetchID  string
	err      error
}

type fakeSyncIDStore struct {
	id  string
	err error
}

func (f *fakeSyncIDStore) Get() string         { return f.id }
func (f *fakeSyncIDStore) Set(id string) error { f.id = id; return f.err }

func (f *fakeSyncClient) Create(data []byte) (string, error) {
	f.created = data
	return "new-id", f.err
}

func (f *fakeSyncClient) Update(id string, data []byte) error {
	f.updateID, f.updated = id, data
	return f.err
}

func (f *fakeSyncClient) Fetch(id string) ([]byte, error) {
	f.fetchID = id
	return f.fetched, f.err
}

func TestSyncPushCreatesOrUpdates(t *testing.T) {
	p := &Profile{Version: 1, EnabledShells: []string{"bash"}}
	fake := &fakeSyncClient{}
	store := &fakeSyncIDStore{}
	sync := NewSync(fake, store)

	id, err := sync.Push(p)
	if err != nil || id != "new-id" || store.id != "new-id" || len(fake.created) == 0 {
		t.Fatalf("create = (%q, %v), data=%q", id, err, fake.created)
	}
	store.id = "existing"
	id, err = sync.Push(p)
	if err != nil || id != "existing" || fake.updateID != "existing" || len(fake.updated) == 0 {
		t.Fatalf("update = (%q, %v), target=%q data=%q", id, err, fake.updateID, fake.updated)
	}
}

func TestSyncFetchValidatesBeforeApply(t *testing.T) {
	fake := &fakeSyncClient{fetched: []byte(`{"version":1,"enabled_shells":["fish"]}`)}
	store := &fakeSyncIDStore{}
	p, err := NewSync(fake, store).Fetch("id")
	if err != nil || len(p.EnabledShells) != 1 || p.EnabledShells[0] != "fish" {
		t.Fatalf("Fetch() = (%+v, %v)", p, err)
	}
	if store.id != "id" {
		t.Fatalf("fetched id was not persisted: %q", store.id)
	}

	fake.fetched = []byte(`{"version":99}`)
	if _, err := NewSync(fake, store).Fetch("id"); err == nil {
		t.Fatal("expected unsupported version to fail")
	}
	fake.err = errors.New("offline")
	if _, err := NewSync(fake, store).Fetch("id"); !errors.Is(err, fake.err) {
		t.Fatalf("expected transport error, got %v", err)
	}
}

func TestSyncPushReportsFailures(t *testing.T) {
	p := &Profile{Version: 1}
	boom := errors.New("boom")
	for name, sync := range map[string]*Sync{
		"create": NewSync(&fakeSyncClient{err: boom}, &fakeSyncIDStore{}),
		"update": NewSync(&fakeSyncClient{err: boom}, &fakeSyncIDStore{id: "x"}),
		"store":  NewSync(&fakeSyncClient{}, &fakeSyncIDStore{err: boom}),
	} {
		if id, err := sync.Push(p); id != "" || !errors.Is(err, boom) {
			t.Errorf("%s: Push() = (%q, %v)", name, id, err)
		}
	}
}

func TestSyncFetchChoosesAndPersistsID(t *testing.T) {
	doc := []byte(`{"version":1}`)

	client := &fakeSyncClient{fetched: doc}
	if _, err := NewSync(client, &fakeSyncIDStore{id: "saved"}).Fetch(""); err != nil || client.fetchID != "saved" {
		t.Errorf("configured id not used: %q, %v", client.fetchID, err)
	}

	store := &fakeSyncIDStore{id: "saved"}
	if _, err := NewSync(client, store).Fetch("other"); err != nil || client.fetchID != "other" || store.id != "saved" {
		t.Errorf("explicit id: fetched %q, stored %q, %v", client.fetchID, store.id, err)
	}

	client = &fakeSyncClient{fetched: doc}
	_, err := NewSync(client, &fakeSyncIDStore{}).Fetch("")
	if err == nil || !strings.HasPrefix(err.Error(), "no gist configured") || client.fetchID != "" {
		t.Errorf("no id: fetched %q, %v", client.fetchID, err)
	}

	boom := errors.New("boom")
	if p, err := NewSync(client, &fakeSyncIDStore{err: boom}).Fetch("id"); p != nil || !errors.Is(err, boom) {
		t.Errorf("store failure: %+v, %v", p, err)
	}
}

func TestConfigSyncIDStorePersists(t *testing.T) {
	sandbox(t)
	if err := (ConfigSyncIDStore{}).Set("abc"); err != nil {
		t.Fatal(err)
	}
	config.Reset()
	if err := config.Init(); err != nil {
		t.Fatal(err)
	}
	if got := (ConfigSyncIDStore{}).Get(); got != "abc" {
		t.Errorf("Get() = %q", got)
	}
}

// TestHelperProcess stands in for gh; it is not a test of its own.
func TestHelperProcess(*testing.T) {
	if os.Getenv("GH_HELPER") == "" {
		return
	}
	fmt.Println(os.Getenv("GH_OUTPUT"))
	if os.Getenv("GH_HELPER") == "fail" {
		os.Exit(1)
	}
	os.Exit(0)
}

// fakeGH returns a client whose gh runs TestHelperProcess, recording argv.
func fakeGH(mode, output string, args *[]string) *GitHubCLIClient {
	return &GitHubCLIClient{command: func(name string, arg ...string) *exec.Cmd {
		*args = append([]string{name}, arg...)
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
		cmd.Env = append(os.Environ(), "GH_HELPER="+mode, "GH_OUTPUT="+output)
		return cmd
	}}
}

func TestGitHubCLIClient(t *testing.T) {
	var args []string
	id, err := fakeGH("ok", "https://gist.github.com/u/abc123", &args).Create([]byte("{}"))
	if err != nil || id != "abc123" {
		t.Fatalf("Create() = (%q, %v)", id, err)
	}
	assertRemoved(t, args[len(args)-1])

	if err := fakeGH("ok", "", &args).Update("abc", []byte("{}")); err != nil {
		t.Fatalf("Update() = %v", err)
	}
	if !slices.Contains(args, "abc") {
		t.Errorf("Update args = %v", args)
	}
	assertRemoved(t, args[len(args)-1])

	out, err := fakeGH("ok", "doc", &args).Fetch("abc")
	if err != nil || strings.TrimSpace(string(out)) != "doc" {
		t.Errorf("Fetch() = (%q, %v)", out, err)
	}
}

func TestGitHubCLIClientFailures(t *testing.T) {
	var args []string
	c := fakeGH("fail", "denied", &args)
	_, createErr := c.Create(nil)
	updateErr := c.Update("abc", nil)
	_, fetchErr := c.Fetch("abc")
	for prefix, err := range map[string]error{
		"creating gist: ":     createErr,
		"updating gist abc: ": updateErr,
		"fetching gist abc: ": fetchErr,
	} {
		if err == nil || !strings.HasPrefix(err.Error(), prefix) {
			t.Errorf("error = %v, want prefix %q", err, prefix)
		}
	}
}

func assertRemoved(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("temporary directory of %s not removed: %v", path, err)
	}
}

func TestGitHubCLIClientTempDirFailure(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, missing)
	}
	var args []string
	c := fakeGH("ok", "", &args)
	if _, err := c.Create(nil); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Create() = %v", err)
	}
	if err := c.Update("abc", nil); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Update() = %v", err)
	}
	if args != nil {
		t.Errorf("gh ran without a file: %v", args)
	}
}

func TestWriteGistFileCleansUpAfterFailedWrite(t *testing.T) {
	boom := errors.New("disk full")
	var written string
	orig := writeFile
	writeFile = func(name string, _ []byte, _ fs.FileMode) error {
		written = name
		return boom
	}
	t.Cleanup(func() { writeFile = orig })

	filename, cleanup, err := writeGistFile(nil)
	if filename != "" || cleanup != nil || !errors.Is(err, boom) {
		t.Errorf("writeGistFile() = (%q, %v)", filename, err)
	}
	assertRemoved(t, written)
}

func TestNewGitHubCLIClient(t *testing.T) {
	sandbox(t)
	if _, err := NewGitHubCLIClient(); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Errorf("without gh: %v", err)
	}
	name := "gh"
	if os.PathSeparator == '\\' {
		name = "gh.exe"
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	c, err := NewGitHubCLIClient()
	if err != nil || c.command == nil {
		t.Errorf("with gh: (%+v, %v)", c, err)
	}
}
