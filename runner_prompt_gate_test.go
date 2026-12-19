package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type allowlistKey struct {
	file   string
	symbol string
	rule   string
}

// runnerPromptAllowlist lists interactive prompts and privileged commands under
// cmd/ and internal/ that do not reference env.TerminalOwned directly inside
// their enclosing function. Every entry requires a one-line reason and must
// match a live site in the repository.
var runnerPromptAllowlist = map[allowlistKey]string{
	{
		file:   "cmd/motd.go",
		symbol: "motdConfigCmd.RunE",
		rule:   "huh.Run",
	}: "Cobra command path outside the TUI (reached from the TUI only through app.RunExternal, which releases the terminal)",
	{
		file:   "cmd/sunset.go",
		symbol: "RunSunsetSetupFlow",
		rule:   "huh.Run",
	}: "Cobra command path outside the TUI, or reached from the TUI only via app.RunExternal which releases the terminal",
	{
		file:   "cmd/extra_helpers.go",
		symbol: "maybePromptForSunsetSetup",
		rule:   "huh.Run",
	}: "Cobra install post-hook outside the TUI",
	{
		file:   "internal/install/windows.go",
		symbol: "windowsPromptConfirm",
		rule:   "huh.Run",
	}: "closure whose only caller (ensureWindowsManagersBootstrap) guards with env.TerminalOwned()",
}

type promptViolation struct {
	file   string
	line   int
	symbol string
	rule   string
	detail string
}

func (v promptViolation) key() allowlistKey {
	return allowlistKey{file: v.file, symbol: v.symbol, rule: v.rule}
}

func TestNoUnguardedPromptsOrSudoInRunners(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	var violations []promptViolation

	for _, root := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			rel := filepath.ToSlash(path)
			violations = append(violations, scanFileForUnguardedPrompts(fset, file, rel)...)
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", root, err)
		}
	}

	matched := make(map[allowlistKey]bool, len(runnerPromptAllowlist))
	for _, v := range violations {
		reason, ok := runnerPromptAllowlist[v.key()]
		if !ok {
			t.Errorf("%s:%d (%s): unguarded %s (%s) — guard with env.TerminalOwned() or add an allowlist entry with a reason",
				v.file, v.line, v.symbol, v.rule, v.detail)
			continue
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("allowlist entry %+v must have a non-empty reason", v.key())
		}
		matched[v.key()] = true
	}

	for k := range runnerPromptAllowlist {
		if !matched[k] {
			t.Errorf("stale allowlist entry %+v: no matching site found", k)
		}
	}
}

func scanFileForUnguardedPrompts(fset *token.FileSet, file *ast.File, relPath string) []promptViolation {
	envAlias := importAlias(file, "github.com/tuna-os/bluefin-cli/internal/env", "")
	huhAlias := importAlias(file, "charm.land/huh/v2", "/huh")

	type fnScope struct {
		symbol  string
		guarded bool
		huhVars map[string]bool
	}

	var violations []promptViolation
	var stack []ast.Node
	var fnStack []fnScope

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			switch top.(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				fnStack = fnStack[:len(fnStack)-1]
			}
			return true
		}

		var outerVars map[string]bool
		if len(fnStack) > 0 {
			outerVars = fnStack[len(fnStack)-1].huhVars
		}

		switch node := n.(type) {
		case *ast.FuncDecl:
			if node.Body == nil {
				return false
			}
			fnStack = append(fnStack, fnScope{
				symbol:  funcSymbolName(node, stack),
				guarded: referencesTerminalOwned(node.Body, envAlias),
				huhVars: collectHuhVars(node.Body, huhAlias, outerVars),
			})
		case *ast.FuncLit:
			if node.Body == nil {
				return false
			}
			fnStack = append(fnStack, fnScope{
				symbol:  funcSymbolName(node, stack),
				guarded: referencesTerminalOwned(node.Body, envAlias),
				huhVars: collectHuhVars(node.Body, huhAlias, outerVars),
			})
		case *ast.CallExpr:
			if len(fnStack) > 0 && fnStack[len(fnStack)-1].guarded {
				break
			}
			symbol := "<package-level>"
			var huhVars map[string]bool
			if len(fnStack) > 0 {
				cur := fnStack[len(fnStack)-1]
				symbol = cur.symbol
				huhVars = cur.huhVars
			}
			if v, ok := checkCall(fset, node, relPath, symbol, huhAlias, huhVars); ok {
				violations = append(violations, v)
			}
		}

		stack = append(stack, n)
		return true
	})

	return violations
}

func checkCall(fset *token.FileSet, call *ast.CallExpr, relPath, symbol, huhAlias string, huhVars map[string]bool) (promptViolation, bool) {
	pos := fset.Position(call.Pos())
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Run" {
		if isHuhNewExpr(sel.X, huhAlias, huhVars) {
			return promptViolation{
				file:   relPath,
				line:   pos.Line,
				symbol: symbol,
				rule:   "huh.Run",
				detail: "interactive huh .Run() call",
			}, true
		}
	}
	if cmdName, ok := privilegedCmdName(call); ok {
		return promptViolation{
			file:   relPath,
			line:   pos.Line,
			symbol: symbol,
			rule:   cmdName,
			detail: fmt.Sprintf("privileged command %q invocation", cmdName),
		}, true
	}
	return promptViolation{}, false
}

func privilegedCmdName(call *ast.CallExpr) (string, bool) {
	if len(call.Args) == 0 {
		return "", false
	}
	if cmd, ok := stringLiteral(call.Args[0]); ok && (cmd == "sudo" || cmd == "doas") {
		return cmd, true
	}
	if len(call.Args) >= 2 && isSelectorCall(call.Fun, "exec", "CommandContext") {
		if cmd, ok := stringLiteral(call.Args[1]); ok && (cmd == "sudo" || cmd == "doas") {
			return cmd, true
		}
	}
	return "", false
}

func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return val, true
}

func isSelectorCall(expr ast.Expr, pkgName, funcName string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != funcName {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkgName
}

func importAlias(file *ast.File, exactPath, suffix string) string {
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if p != exactPath && (suffix == "" || (!strings.HasSuffix(p, suffix) && !strings.Contains(p, suffix+"/"))) {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" {
				return ""
			}
			return imp.Name.Name
		}
		parts := strings.Split(p, "/")
		last := parts[len(parts)-1]
		// Strip major version suffix like /v2.
		if strings.HasPrefix(last, "v") && len(parts) >= 2 {
			if _, err := strconv.Atoi(last[1:]); err == nil {
				return parts[len(parts)-2]
			}
		}
		return last
	}
	return ""
}

func referencesTerminalOwned(body *ast.BlockStmt, envAlias string) bool {
	if envAlias == "" || body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		if n != body {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
		}
		if envAlias == "." {
			if id, ok := n.(*ast.Ident); ok && id.Name == "TerminalOwned" {
				found = true
				return false
			}
			return true
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "TerminalOwned" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == envAlias {
			found = true
			return false
		}
		return true
	})
	return found
}

func collectHuhVars(body *ast.BlockStmt, huhAlias string, outer map[string]bool) map[string]bool {
	vars := make(map[string]bool, len(outer))
	for k, v := range outer {
		vars[k] = v
	}
	if huhAlias == "" || body == nil {
		return vars
	}

	// Iterate to a small fixpoint so chained reassignments like
	// `form := huh.NewForm(...); form = form.WithTheme(...)` are tracked.
	for {
		changed := false
		ast.Inspect(body, func(n ast.Node) bool {
			if n != body {
				if _, isLit := n.(*ast.FuncLit); isLit {
					return false
				}
			}
			switch s := n.(type) {
			case *ast.AssignStmt:
				for i, rhs := range s.Rhs {
					if i >= len(s.Lhs) {
						break
					}
					if id, ok := s.Lhs[i].(*ast.Ident); ok && id.Name != "_" && !vars[id.Name] {
						if isHuhNewExpr(rhs, huhAlias, vars) {
							vars[id.Name] = true
							changed = true
						}
					}
				}
			case *ast.ValueSpec:
				for i, rhs := range s.Values {
					if i >= len(s.Names) {
						break
					}
					id := s.Names[i]
					if id.Name != "_" && !vars[id.Name] && isHuhNewExpr(rhs, huhAlias, vars) {
						vars[id.Name] = true
						changed = true
					}
				}
			}
			return true
		})
		if !changed {
			break
		}
	}
	return vars
}

func isHuhNewExpr(expr ast.Expr, huhAlias string, huhVars map[string]bool) bool {
	if huhAlias == "" {
		return false
	}
	for expr != nil {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return huhVars[e.Name]
		case *ast.CallExpr:
			sel, ok := e.Fun.(*ast.SelectorExpr)
			if !ok {
				if huhAlias == "." {
					if id, ok := e.Fun.(*ast.Ident); ok && strings.HasPrefix(id.Name, "New") {
						return true
					}
				}
				return false
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == huhAlias && strings.HasPrefix(sel.Sel.Name, "New") {
				return true
			}
			expr = sel.X
		default:
			return false
		}
	}
	return false
}

func funcSymbolName(fn ast.Node, ancestors []ast.Node) string {
	switch f := fn.(type) {
	case *ast.FuncDecl:
		if f.Recv != nil && len(f.Recv.List) > 0 {
			return exprTypeName(f.Recv.List[0].Type) + "." + f.Name.Name
		}
		return f.Name.Name
	case *ast.FuncLit:
		// Check enclosing ValueSpec / KeyValueExpr / FuncDecl for a readable name.
		for i := len(ancestors) - 1; i >= 0; i-- {
			switch a := ancestors[i].(type) {
			case *ast.FuncDecl:
				return a.Name.Name + ".func"
			case *ast.KeyValueExpr:
				field := ""
				if id, ok := a.Key.(*ast.Ident); ok {
					field = id.Name
				}
				for j := i - 1; j >= 0; j-- {
					if vs, ok := ancestors[j].(*ast.ValueSpec); ok && len(vs.Names) > 0 {
						if field != "" {
							return vs.Names[0].Name + "." + field
						}
						return vs.Names[0].Name
					}
				}
				if field != "" {
					return field
				}
			case *ast.ValueSpec:
				if len(a.Names) > 0 {
					return a.Names[0].Name
				}
			}
		}
		return "<closure>"
	default:
		return "<unknown>"
	}
}

func exprTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return exprTypeName(e.X)
	case *ast.IndexExpr:
		return exprTypeName(e.X)
	default:
		return "?"
	}
}

func TestRunnerPromptGateDetectsViolations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		src      string
		wantRule string
	}{
		{
			name: "unguarded chained huh.NewConfirm().Run()",
			src: `package sample
import "charm.land/huh/v2"
func prompt() error {
	return huh.NewConfirm().Title("hi").Run()
}
`,
			wantRule: "huh.Run",
		},
		{
			name: "unguarded huh form variable Run()",
			src: `package sample
import "charm.land/huh/v2"
func prompt() error {
	f := huh.NewForm(huh.NewGroup(huh.NewInput()))
	return f.Run()
}
`,
			wantRule: "huh.Run",
		},
		{
			name: "unguarded sudo command",
			src: `package sample
import "os/exec"
func install() error {
	return exec.Command("sudo", "apk", "add", "git").Run()
}
`,
			wantRule: "sudo",
		},
		{
			name: "unguarded doas helper call",
			src: `package sample
func install() error {
	return run("doas", "apk", "add", "git")
}
func run(string, ...string) error { return nil }
`,
			wantRule: "doas",
		},
		{
			name: "guarded with env.TerminalOwned passes",
			src: `package sample
import (
	"os/exec"
	"github.com/tuna-os/bluefin-cli/internal/env"
)
func install() error {
	if env.TerminalOwned() {
		return exec.Command("sudo", "-n", "apk", "add", "git").Run()
	}
	return exec.Command("sudo", "apk", "add", "git").Run()
}
`,
			wantRule: "",
		},
		{
			name: "form builder closure without Run passes",
			src: `package sample
import "charm.land/huh/v2"
func menuScreen() func() *huh.Form {
	return func() *huh.Form {
		return huh.NewForm(huh.NewGroup(huh.NewConfirm()))
	}
}
`,
			wantRule: "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "sample.go", tc.src, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := scanFileForUnguardedPrompts(fset, file, "sample.go")
			if tc.wantRule == "" {
				if len(got) != 0 {
					t.Fatalf("expected no violations, got %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].rule != tc.wantRule {
				t.Fatalf("got violations %+v, want 1 violation with rule %q", got, tc.wantRule)
			}
		})
	}
}
