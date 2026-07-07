package lint033

import (
	"go/ast"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var (
	allowedPackageFlag   string
	internalPrefixesFlag string
)

var Analyzer = &analysis.Analyzer{
	Name: "lint033",
	Doc:  "LINT-033: raw external errors must be wrapped with the configured errors package",
	Run:  run,
}

func init() {
	Analyzer.Flags.StringVar(
		&allowedPackageFlag,
		"package",
		"daiteo.io/core/errors",
		"package allowed to create or wrap errors",
	)
	Analyzer.Flags.StringVar(
		&internalPrefixesFlag,
		"internal-prefixes",
		"daiteo.io/,go.temporal.io/sdk/temporal",
		"comma-separated import path prefixes treated as internal error sources",
	)
}

func run(pass *analysis.Pass) (interface{}, error) {
	if allowedPackageFlag == "" {
		return nil, nil
	}

	for _, f := range pass.Files {
		checkImports(pass, f)
		checkRawErrorReturns(pass, f)
	}

	return nil, nil
}

func checkImports(pass *analysis.Pass, f *ast.File) {
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if path == "errors" {
			pass.Reportf(spec.Path.Pos(), "LINT-033: use %q instead of the standard errors package", allowedPackageFlag)
		}
	}
}

func checkRawErrorReturns(pass *analysis.Pass, f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}

		tainted := map[*types.Var]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				updateTaintedVars(pass, tainted, stmt)
			case *ast.ValueSpec:
				updateTaintedValues(pass, tainted, stmt)
			case *ast.ReturnStmt:
				for _, result := range stmt.Results {
					if isRawExternalError(pass, tainted, result) {
						pass.Reportf(result.Pos(), "LINT-033: raw external error must be wrapped with %q before returning", allowedPackageFlag)
					}
				}
			}
			return true
		})

		return false
	})
}

func updateTaintedValues(pass *analysis.Pass, tainted map[*types.Var]bool, spec *ast.ValueSpec) {
	for i, name := range spec.Names {
		obj, ok := pass.TypesInfo.Defs[name].(*types.Var)
		if !ok {
			continue
		}
		if i >= len(spec.Values) {
			delete(tainted, obj)
			continue
		}
		if isRawExternalError(pass, tainted, spec.Values[i]) {
			tainted[obj] = true
			continue
		}
		delete(tainted, obj)
	}
}

func updateTaintedVars(pass *analysis.Pass, tainted map[*types.Var]bool, stmt *ast.AssignStmt) {
	if len(stmt.Rhs) == 1 {
		if tuple, ok := pass.TypesInfo.TypeOf(stmt.Rhs[0]).(*types.Tuple); ok {
			for i, lhs := range stmt.Lhs {
				obj := assignedVar(pass, lhs)
				if obj == nil {
					continue
				}
				if i < tuple.Len() && isErrorType(tuple.At(i).Type()) && isForbiddenPackage(pass, exprPackagePath(pass, stmt.Rhs[0])) {
					tainted[obj] = true
					continue
				}
				delete(tainted, obj)
			}
			return
		}
	}

	for i, lhs := range stmt.Lhs {
		obj := assignedVar(pass, lhs)
		if obj == nil {
			continue
		}
		if i < len(stmt.Rhs) && isRawExternalError(pass, tainted, stmt.Rhs[i]) {
			tainted[obj] = true
			continue
		}
		delete(tainted, obj)
	}
}

func assignedVar(pass *analysis.Pass, expr ast.Expr) *types.Var {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Name == "_" {
		return nil
	}
	if obj, ok := pass.TypesInfo.Defs[ident].(*types.Var); ok {
		return obj
	}
	if obj, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok {
		return obj
	}
	return nil
}

func isRawExternalError(pass *analysis.Pass, tainted map[*types.Var]bool, expr ast.Expr) bool {
	if !isErrorType(pass.TypesInfo.TypeOf(expr)) {
		return false
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if ident.Name == "nil" {
			return false
		}
		if obj, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && tainted[obj] {
			return true
		}
		return false
	}

	path := exprPackagePath(pass, expr)
	return isForbiddenPackage(pass, path)
}

func isForbiddenPackage(pass *analysis.Pass, path string) bool {
	return path != "" && path != pass.Pkg.Path() && path != allowedPackageFlag && !isInternalPackage(path)
}

func isInternalPackage(path string) bool {
	for _, prefix := range strings.Split(internalPrefixesFlag, ",") {
		prefix = strings.TrimSpace(prefix)
		if prefix == "" {
			continue
		}
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func exprPackagePath(pass *analysis.Pass, expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.CallExpr:
		return exprPackagePath(pass, e.Fun)
	case *ast.SelectorExpr:
		if path := exprPackagePath(pass, e.X); path != "" {
			return path
		}
		if obj := pass.TypesInfo.Uses[e.Sel]; obj != nil && obj.Pkg() != nil {
			return obj.Pkg().Path()
		}
	case *ast.Ident:
		obj := pass.TypesInfo.Uses[e]
		if obj == nil {
			obj = pass.TypesInfo.Defs[e]
		}
		switch obj := obj.(type) {
		case *types.PkgName:
			return obj.Imported().Path()
		case *types.Func:
			if obj.Pkg() != nil {
				return obj.Pkg().Path()
			}
		case *types.Var:
			if obj.Pkg() != nil {
				return obj.Pkg().Path()
			}
		}
	}
	return ""
}

func isErrorType(t types.Type) bool {
	if t == nil {
		return false
	}
	errType := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	return types.Implements(t, errType)
}
