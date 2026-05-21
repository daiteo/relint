package lint028

import (
	"go/ast"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "lint028",
	Doc:      "LINT-028: exported fields in model structs must declare a gorm tag",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	if pass.Pkg.Name() != "model" {
		return nil, nil
	}

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	ignoredTypes := map[string]bool{}

	insp.Preorder([]ast.Node{(*ast.TypeSpec)(nil)}, func(n ast.Node) {
		ts := n.(*ast.TypeSpec)
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return
		}

		for _, field := range st.Fields.List {
			if !isGormIgnored(field.Tag) {
				continue
			}
			collectTypeNames(field.Type, ignoredTypes)
		}
	})

	insp.Preorder([]ast.Node{(*ast.TypeSpec)(nil)}, func(n ast.Node) {
		ts := n.(*ast.TypeSpec)
		if ignoredTypes[ts.Name.Name] {
			return
		}

		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return
		}

		for _, field := range st.Fields.List {
			if len(field.Names) == 0 {
				continue
			}

			hasGorm := hasTagKey(field.Tag, "gorm")
			for _, name := range field.Names {
				if !name.IsExported() {
					continue
				}
				if hasGorm {
					continue
				}
				pass.Reportf(name.Pos(), "LINT-028: exported model field %q must declare a gorm tag", name.Name)
			}
		}
	})

	return nil, nil
}

func collectTypeNames(expr ast.Expr, names map[string]bool) {
	switch typ := expr.(type) {
	case *ast.Ident:
		names[typ.Name] = true
	case *ast.StarExpr:
		collectTypeNames(typ.X, names)
	case *ast.ArrayType:
		collectTypeNames(typ.Elt, names)
	case *ast.MapType:
		collectTypeNames(typ.Value, names)
	}
}

func hasTagKey(tag *ast.BasicLit, key string) bool {
	_, ok := tagValue(tag, key)
	return ok
}

func isGormIgnored(tag *ast.BasicLit) bool {
	value, ok := tagValue(tag, "gorm")
	if !ok {
		return false
	}

	for _, part := range strings.Split(value, ";") {
		if part == "-" {
			return true
		}
		if strings.HasPrefix(part, "-:") {
			return true
		}
	}
	return false
}

func tagValue(tag *ast.BasicLit, key string) (string, bool) {
	if tag == nil {
		return "", false
	}
	if len(tag.Value) < 2 {
		return "", false
	}
	unquoted, err := strconv.Unquote(tag.Value)
	if err != nil {
		return "", false
	}
	value, ok := reflect.StructTag(unquoted).Lookup(key)
	return value, ok
}
