package all

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestWrapSkipIgnoredFilesSkipsTestFiles(t *testing.T) {
	fset := token.NewFileSet()
	regularFile := mustParseFile(t, fset, "regular.go", "package example\n")
	testFile := mustParseFile(t, fset, "regular_test.go", "package example\n")

	reported := []analysis.Diagnostic{}
	analyzer := wrapSkipIgnoredFiles(&analysis.Analyzer{
		Name: "test",
		Doc:  "test analyzer",
		Run: func(pass *analysis.Pass) (interface{}, error) {
			if len(pass.Files) != 1 {
				t.Fatalf("len(pass.Files) = %d, want 1", len(pass.Files))
			}
			if pass.Files[0] != regularFile {
				t.Fatal("test file was not filtered out of pass.Files")
			}

			pass.Report(analysis.Diagnostic{Pos: regularFile.Package, Message: "regular"})
			pass.Report(analysis.Diagnostic{Pos: testFile.Package, Message: "test"})

			return nil, nil
		},
	})

	pass := &analysis.Pass{
		Fset:  fset,
		Files: []*ast.File{regularFile, testFile},
		Report: func(d analysis.Diagnostic) {
			reported = append(reported, d)
		},
	}

	if _, err := analyzer.Run(pass); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if len(reported) != 1 {
		t.Fatalf("len(reported) = %d, want 1", len(reported))
	}
	if reported[0].Message != "regular" {
		t.Fatalf("reported[0].Message = %q, want %q", reported[0].Message, "regular")
	}
}

func mustParseFile(t *testing.T, fset *token.FileSet, filename, src string) *ast.File {
	t.Helper()

	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile(%q) error = %v", filename, err)
	}

	return file
}
