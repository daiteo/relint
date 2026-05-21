package lint011

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "lint011",
	Doc:      "LINT-011: if and else-if headers must be on a single line",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		if pass.Fset.Position(stmt.If).Line == pass.Fset.Position(stmt.Body.Lbrace).Line {
			return
		}

		pass.Reportf(stmt.If, "LINT-011: if header must be on a single line")
	})

	return nil, nil
}
