package gomut

import (
	"go/ast"
	"go/token"
	"strconv"
)

func skipMutationSubtree(node ast.Node, logImports map[string]string) bool {
	switch node := node.(type) {
	case *ast.GenDecl:
		return node.Tok == token.IMPORT
	case *ast.CallExpr:
		return isLoggingCall(node, logImports)
	default:
		return false
	}
}

func loggingImports(imports []*ast.ImportSpec) map[string]string {
	packages := make(map[string]string)

	for _, spec := range imports {
		path, _ := strconv.Unquote(spec.Path.Value)

		var name string

		switch path {
		case "log":
			name = "log"
		case "log/slog":
			name = "slog"
		default:
			continue
		}

		if spec.Name != nil {
			name = spec.Name.Name
		}

		// Use the import path as the key for dot imports so both packages
		// can be dot-imported in the same file.
		switch name {
		case ".":
			packages["."+path] = path
		case "_":
			continue
		default:
			packages[name] = path
		}
	}

	return packages
}

func isLoggingCall(call *ast.CallExpr, logImports map[string]string) bool {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		name, ok := ast.Unparen(fun.X).(*ast.Ident)

		// The parser resolves local declarations and leaves package names
		// unresolved. A declaration here shadows the import in this scope.
		return ok && name.Obj == nil && isLoggingFunction(logImports[name.Name], fun.Sel.Name)
	case *ast.Ident:
		return fun.Obj == nil && (isLoggingFunction(logImports[".log"], fun.Name) ||
			isLoggingFunction(logImports[".log/slog"], fun.Name))
	default:
		return false
	}
}

func isLoggingFunction(path, name string) bool {
	switch path {
	case "log":
		switch name {
		case "Print", "Printf", "Println":
			return true
		}
	case "log/slog":
		switch name {
		case "Debug", "DebugContext", "Info", "InfoContext", "Warn", "WarnContext",
			"Error", "ErrorContext", "Log", "LogAttrs":
			return true
		}
	}

	return false
}
