package lint033_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/daiteo/relint/rules/lint033"
)

func TestAnalyzer(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(thisFile), "..", "..", "example")

	lint033.Analyzer.Flags.Set("package", "github.com/daiteo/relint/example/src/lint033/pkgerrors")
	t.Cleanup(func() { lint033.Analyzer.Flags.Set("package", "daiteo.io/core/errors") })

	analysistest.Run(t, testdata, lint033.Analyzer, "lint033", "lint033ok")
}

func TestAnalyzerAllowsInternalPrefixes(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(thisFile), "testdata")

	lint033.Analyzer.Flags.Set("package", "daiteo.io/core/errors")
	lint033.Analyzer.Flags.Set("internal-prefixes", "daiteo.io/,go.temporal.io/sdk/temporal")
	t.Cleanup(func() {
		lint033.Analyzer.Flags.Set("package", "daiteo.io/core/errors")
		lint033.Analyzer.Flags.Set("internal-prefixes", "daiteo.io/,go.temporal.io/sdk/temporal")
	})

	analysistest.Run(t, testdata, lint033.Analyzer, "lint033internal")
}
