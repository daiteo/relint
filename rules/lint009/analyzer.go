package lint009

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var (
	exceptionsFlag string
)

var Analyzer = &analysis.Analyzer{
	Name:     "lint009",
	Doc:      "LINT-009: package name must not be plural",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func init() {
	Analyzer.Flags.StringVar(
		&exceptionsFlag,
		"exceptions",
		"*types,params,errors",
		"comma-separated list of package names or *suffix patterns exempt from the plural check",
	)
}

func parseSet(flag string) map[string]bool {
	m := make(map[string]bool)
	for _, s := range strings.Split(flag, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			m[s] = true
		}
	}
	return m
}

func run(pass *analysis.Pass) (interface{}, error) {
	exceptions := parseSet(exceptionsFlag)

	pkgName := pass.Pkg.Name()
	if !isPluralPackageName(pkgName) || isExceptedPackageName(pkgName, exceptions) {
		return nil, nil
	}

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reported := false
	insp.Preorder([]ast.Node{(*ast.File)(nil)}, func(n ast.Node) {
		if reported {
			return
		}
		f := n.(*ast.File)
		pass.Reportf(f.Name.Pos(), "LINT-009: package name %q must not be plural", pkgName)
		reported = true
	})

	return nil, nil
}

func isExceptedPackageName(name string, exceptions map[string]bool) bool {
	for exception := range exceptions {
		if exception == name {
			return true
		}
		suffix, ok := strings.CutPrefix(exception, "*")
		if ok && suffix != "" && strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func isPluralPackageName(name string) bool {
	name = strings.TrimSpace(strings.ToLower(name))
	if len(name) < 2 {
		return false
	}
	if !strings.HasSuffix(name, "s") {
		return false
	}

	// Common singular endings that should not be treated as plural.
	if strings.HasSuffix(name, "ss") || strings.HasSuffix(name, "us") || strings.HasSuffix(name, "is") {
		return false
	}

	return true
}
