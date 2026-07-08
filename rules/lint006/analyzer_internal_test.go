package lint006

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildModuleFxIndexSkipsHiddenDirs(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	writeFile := func(path string, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeFile(filepath.Join(root, "app", "module.go"), `package app

import (
	"example.com/app/service"
	"go.uber.org/fx"
)

var Module = fx.Provide(service.New)
`)
	writeFile(filepath.Join(root, ".venv", "module.go"), `package hidden

import (
	"example.com/app/hiddenservice"
	"go.uber.org/fx"
)

var Module = fx.Provide(hiddenservice.New)
`)

	index := buildModuleFxIndex(root)
	if !index.byPkg["example.com/app/service"]["New"] {
		t.Fatal("expected non-hidden fx provider to be indexed")
	}
	if index.byPkg["example.com/app/hiddenservice"]["New"] {
		t.Fatal("expected hidden fx provider to be skipped")
	}
}
