package lint005

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "lint005",
	Doc:      "LINT-005: functions with more than 4 parameters should use a params struct",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if !fn.Name.IsExported() {
			return
		}

		if fn.Type.Params == nil {
			return
		}

		count := 0
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				count++
			} else {
				count += len(field.Names)
			}
		}

		if count > 4 {
			paramsStructName := suggestedParamsStructName(pass.Pkg.Name(), fn)
			pass.Reportf(fn.Name.Pos(), "LINT-005: function %q has %d parameters, consider using a %s struct", fn.Name.Name, count, paramsStructName)
		}
	})

	return nil, nil
}

func suggestedParamsStructName(pkgName string, fn *ast.FuncDecl) string {
	if fn.Name.Name != "New" || fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return fn.Name.Name + "Params"
	}

	resultName := resultTypeName(fn.Type.Results.List[0].Type)
	if resultName == "" {
		return fn.Name.Name + "Params"
	}
	if strings.EqualFold(pkgName, resultName) {
		return "Params"
	}

	return resultName + "Params"
}

func resultTypeName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return resultTypeName(expr.X)
	case *ast.SelectorExpr:
		return expr.Sel.Name
	default:
		return ""
	}
}
