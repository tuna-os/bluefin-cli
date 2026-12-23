package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestDomainPackagesDoNotRender keeps presentation out of internal/install and
// internal/shell (#335): they report through internal/notice, and only a render
// package styles text or writes it to the terminal. Handing os.Stdout to a
// child process is not rendering, so that stays allowed.
func TestDomainPackagesDoNotRender(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{"internal/install", "internal/shell", "internal/notice"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Errorf("no Go files in %s; update this gate if the package moved", dir)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range file.Imports {
				if p, _ := strconv.Unquote(imp.Path.Value); strings.HasPrefix(p, "charm.land/lipgloss") {
					t.Errorf("%s: imports %s; style the text in a render package", fset.Position(imp.Pos()), p)
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && printsToTerminal(call) {
					t.Errorf("%s: prints to the terminal; use notice.Emit or return data", fset.Position(call.Pos()))
				}
				return true
			})
		}
	}
}

func printsToTerminal(call *ast.CallExpr) bool {
	for _, name := range []string{"Print", "Printf", "Println"} {
		if isSelectorCall(call.Fun, "fmt", name) {
			return true
		}
		if isSelectorCall(call.Fun, "fmt", "F"+strings.ToLower(name[:1])+name[1:]) && len(call.Args) > 0 {
			return isSelectorCall(call.Args[0], "os", "Stdout") || isSelectorCall(call.Args[0], "os", "Stderr")
		}
	}
	return false
}
