package selfhost

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func build(manifest string) fstest.MapFS {
	return fstest.MapFS{
		"favicon.ico":             {Data: []byte("icon")},
		"build/manifest.json":     {Data: []byte(manifest)},
		"build/assets/app-123.js": {Data: []byte("console.log(1)")},
	}
}

func TestPrepareUnpacksOnceAndOnChange(t *testing.T) {
	base := t.TempDir()
	var logs []string
	log := func(f string, a ...any) { logs = append(logs, f) }

	if err := Prepare(build(`{"v":1}`), base, log); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(base, "public/build/assets/app-123.js")); err != nil || string(b) != "console.log(1)" {
		t.Fatalf("asset not unpacked: %q %v", b, err)
	}
	for _, d := range []string{"storage/app/private", "storage/framework/sessions", "storage/logs"} {
		if _, err := os.Stat(filepath.Join(base, d)); err != nil {
			t.Errorf("%s missing", d)
		}
	}

	logs = nil
	if err := Prepare(build(`{"v":1}`), base, log); err != nil {
		t.Fatal(err)
	}
	if len(logs) != 0 {
		t.Errorf("same build unpacked again: %v", logs)
	}

	stale := filepath.Join(base, "public/build/assets/app-123.js")
	next := build(`{"v":2}`)
	delete(next, "build/assets/app-123.js")
	next["build/assets/app-456.js"] = &fstest.MapFile{Data: []byte("new")}
	if err := Prepare(next, base, log); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("assets from the previous build were left behind")
	}
}

func TestPrepareLeavesSourceCheckoutsAlone(t *testing.T) {
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "go.mod"), []byte("module app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(build(`{}`), base, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, "public")); !os.IsNotExist(err) {
		t.Error("unpacked into a source checkout")
	}
}

func TestPrepareNeedsABuild(t *testing.T) {
	err := Prepare(fstest.MapFS{"favicon.ico": {}}, t.TempDir(), func(string, ...any) {})
	if err == nil || !strings.Contains(err.Error(), "npm run build") {
		t.Errorf("err = %v", err)
	}
}

func TestDefaultEnvHasFreshSecrets(t *testing.T) {
	a, b := defaultEnv(), defaultEnv()
	if a == b {
		t.Error("two installs got the same Reverb secrets")
	}
	for _, want := range []string{"APP_ENV=production", "DATABASE_URL=sqlite:storage/database.sqlite?_pragma=synchronous(normal)", "BROADCAST_CONNECTION=reverb"} {
		if !strings.Contains(a, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestPrefixWriterTagsWholeLines(t *testing.T) {
	var out bytes.Buffer
	w := &prefixWriter{w: &out, prefix: "[serve] ", mu: &sync.Mutex{}}
	_, _ = w.Write([]byte("hello\nwor"))
	_, _ = w.Write([]byte("ld\n"))
	if got := out.String(); got != "[serve] hello\n[serve] world\n" {
		t.Errorf("got %q", got)
	}
}
