package lint033

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "lint033",
	Doc:      "LINT-033: fictitious identifiers must not be used",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		ident := n.(*ast.Ident)
		if ident.Name != "RelintFictitiousRule" {
			return
		}

		pass.Reportf(ident.Pos(), "LINT-033: fictitious identifier %q must not be used", ident.Name)
	})

	return nil, nil
}
