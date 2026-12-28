// Package namecheck finds string literals in Go code that look like the name of a thing (an
// identifier, a key, a file name) and have no name themselves. A repo runs [Check] as a test, so that
// no new ones come in.
//
// It is a module of its own without dependencies, so that a repo that uses it for a test takes in
// nothing else. It reads the syntax only and builds nothing.
package namecheck

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Literal is one string literal that should have a name.
type Literal struct {
	// Dir is the package folder from the root, with slashes ("." for the root itself).
	Dir string
	// File is the file from the root, with slashes.
	File string
	// Line is the line in the file, from 1.
	Line int
	// Value is the text of the literal.
	Value string
	// Place says what the literal is used for, such as "call x.Get", "map key" or "case".
	Place string
}

// String is the literal as one line for a person.
func (l Literal) String() string {
	return fmt.Sprintf("%s:%d %q (%s)", l.File, l.Line, l.Value, l.Place)
}

var (
	// nameText matches a text that looks like a name: words joined by : . / or -.
	nameText = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*([:./-][A-Za-z0-9_]+)*[:.]?$`)
	// textCall are callees whose string arguments are texts or formats, not names.
	textCall = regexp.MustCompile(`^(errors\.New|fmt\..*|log\..*|slog\..*|panic|print(ln)?|.*\.(Errorf?|Fatalf?|Logf?|Skipf?|Infof?|Warnf?|Debugf?|Printf?|Println|ErrorContext|InfoContext|WarnContext|DebugContext|LogAttrs|With|WithGroup|Wrapf?|Errorw|Note))$`)
	// textFunc are own helpers that build an error or a text; names end so in the Helix repos.
	textFunc = regexp.MustCompile(`(?i)(err|error|errorf|wrap|fail|usage|logf?|warnf?|debugf?|checkRemaining|readArrayBytes|skipBytes|InvalidValue|.no|audit\w*)$`)
	// ownWords are standard library calls whose words belong to the call: a command line flag is
	// declared there and nowhere else (fs is a flag set), and "tcp" is package net's own word.
	ownWords = regexp.MustCompile(`^(flag|fs|net|tls)\.|\.(DialContext|LookupNetIP)$`)
)

// Check compares the literals under root with the debt file, which has one "folder count" line for
// each package that still has some, and # comments. It returns one text for each package with more
// literals than its line allows (none without a line), naming them, and one for each line whose
// package has none left, which is to be removed. A count may be lowered, never raised.
func Check(root, debtFile string) ([]string, error) {
	debt, err := readDebt(debtFile)
	if err != nil {
		return nil, err
	}
	all, err := Scan(root)
	if err != nil {
		return nil, err
	}
	found := map[string][]Literal{}
	var dirs []string
	for _, l := range all {
		if found[l.Dir] == nil {
			dirs = append(dirs, l.Dir)
		}
		found[l.Dir] = append(found[l.Dir], l)
	}
	var out []string
	for _, dir := range dirs {
		if have, allowed := len(found[dir]), debt[dir]; have > allowed {
			var b strings.Builder
			fmt.Fprintf(&b, "%s has %d raw names, %d allowed: use the typed value or named constant of the package that owns the thing", dir, have, allowed)
			for _, l := range found[dir] {
				b.WriteString("\n\t" + l.String())
			}
			out = append(out, b.String())
		}
		delete(debt, dir)
	}
	for dir := range debt {
		out = append(out, fmt.Sprintf("%s: %s has none left: remove the line", filepath.Base(debtFile), dir))
	}
	return out, nil
}

// readDebt reads the counts of a debt file. A file that does not exist is an empty one.
func readDebt(name string) (map[string]int, error) {
	debt := map[string]int{}
	f, err := os.Open(name) //nolint:gosec // the test names its own file
	if os.IsNotExist(err) {
		return debt, nil
	}
	if err != nil {
		return nil, fmt.Errorf("namecheck: %w", err)
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		dir, count, _ := strings.Cut(line, " ")
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("namecheck: %s: bad line %q", name, line)
		}
		debt[dir] = n
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("namecheck: %w", err)
	}
	return debt, nil
}

// Scan reads every Go file under root, except tests, generated files, and the folders testdata,
// vendor, node_modules, hidden ones and other modules. It returns the literals in file order.
//
// Not counted are the values of constants and every place where a literal is fine: imports, struct
// tags, log and error texts, format strings, the words of a standard library call, and the one table
// or String method that says how a typed value is written.
func Scan(root string) ([]Literal, error) {
	var out []Literal
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skipDir(p, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		if ast.IsGenerated(f) {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		dir := filepath.ToSlash(filepath.Dir(rel))
		visit(f, func(l *ast.BasicLit, place string) {
			v, err := strconv.Unquote(l.Value)
			if err != nil || len(v) < 2 || !nameText.MatchString(v) {
				return
			}
			out = append(out, Literal{Dir: dir, File: rel, Line: fset.Position(l.Pos()).Line, Value: v, Place: place})
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("namecheck: %w", err)
	}
	return out, nil
}

// skipDir reports whether the folder p, called name, holds no code of the module.
func skipDir(p, name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "node_modules" || name == "vendor" {
		return true
	}
	_, err := os.Stat(filepath.Join(p, "go.mod"))
	return err == nil
}

// visit calls fn for every string literal that is not in a place where one is fine.
func visit(f *ast.File, fn func(*ast.BasicLit, string)) {
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch x := n.(type) {
		case *ast.ImportSpec, *ast.Field:
			return false // a field's only literal is its tag
		case *ast.GenDecl:
			if x.Tok == token.CONST {
				return false
			}
		case *ast.CallExpr:
			c := callee(x)
			if isText(c) {
				// Only the direct literals are texts; nested calls are looked at on their own.
				stack = append(stack, n)
				for _, a := range x.Args {
					if _, ok := a.(*ast.BasicLit); !ok {
						sub(a, fn)
					}
				}
				stack = stack[:len(stack)-1]
				return false
			}
		case *ast.BasicLit:
			if x.Kind == token.STRING && !spelling(stack, x) {
				fn(x, place(stack, x))
			}
		}
		stack = append(stack, n)
		return true
	})
}

// spelling reports whether the literal is the one place that says how a typed value is written: a
// table from words to typed constants or the other way round, a list of a type's names, or its String
// method. A full identifier ("minecraft:x") never is: those have shared names.
func spelling(stack []ast.Node, l *ast.BasicLit) bool {
	if strings.Contains(l.Value, ":") {
		return false
	}
	typed := func(e ast.Expr) bool {
		switch e.(type) {
		case *ast.Ident, *ast.SelectorExpr:
			return true
		}
		return false
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if platform(stack[i]) {
			return true
		}
		switch x := stack[i].(type) {
		case *ast.KeyValueExpr:
			if i == 0 {
				return false
			}
			if id, isID := x.Key.(*ast.Ident); isID && id.Name == "Op" {
				return true // the operation an error names
			}
			c, ok := stack[i-1].(*ast.CompositeLit)
			if !ok {
				return false
			}
			if x.Key == l {
				return typed(x.Value)
			}
			switch c.Type.(type) {
			case *ast.MapType, *ast.ArrayType:
				return typed(x.Key)
			}
		case *ast.CompositeLit:
			if a, ok := x.Type.(*ast.ArrayType); ok {
				if id, ok := a.Elt.(*ast.Ident); !ok || id.Name != "string" {
					return false
				}
			}
		case *ast.CallExpr, *ast.BinaryExpr, *ast.IndexExpr, *ast.CaseClause:
			if _, ok := x.(*ast.CaseClause); !ok {
				return false
			}
			if i >= 2 && i == len(stack)-1 {
				if sw, ok := stack[i-2].(*ast.SwitchStmt); ok && isPlatform(sw.Tag) {
					return true
				}
			}
		case *ast.ValueSpec:
			if i == len(stack)-1 {
				return true // the variable is its name
			}
			return strings.HasSuffix(strings.ToLower(x.Names[0].Name), "names")
		case *ast.FuncDecl:
			n := strings.ToLower(x.Name.Name)
			return n == "string" || strings.HasSuffix(n, "names") || strings.HasSuffix(n, "name")
		}
	}
	return false
}

// platform reports whether n compares runtime.GOOS or runtime.GOARCH, whose words are Go's own.
func platform(n ast.Node) bool {
	b, ok := n.(*ast.BinaryExpr)
	return ok && isPlatform(b.X)
}

// isPlatform reports whether e is runtime.GOOS or runtime.GOARCH.
func isPlatform(e ast.Expr) bool {
	s, ok := e.(*ast.SelectorExpr)
	return ok && (s.Sel.Name == "GOOS" || s.Sel.Name == "GOARCH")
}

// isText reports whether the string arguments of a call to callee are texts or the call's own words.
func isText(callee string) bool {
	return textCall.MatchString(callee) || textFunc.MatchString(callee) || ownWords.MatchString(callee)
}

// sub visits an expression inside a text call.
func sub(e ast.Expr, fn func(*ast.BasicLit, string)) {
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		return // a text put together
	}
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if c := callee(x); isText(c) {
				return false
			}
		case *ast.Field:
			return x.Tag == nil
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				fn(x, "in text call")
			}
		}
		return true
	})
}

// callee names the function a call calls, as written.
func callee(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if id, ok := f.X.(*ast.Ident); ok {
			return id.Name + "." + f.Sel.Name
		}
		return "?." + f.Sel.Name
	case *ast.IndexExpr:
		if id, ok := f.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return "?"
}

// place says what the literal is used for.
func place(stack []ast.Node, l *ast.BasicLit) string {
	for i := len(stack) - 1; i >= 0; i-- {
		switch x := stack[i].(type) {
		case *ast.BinaryExpr:
			return "binary " + x.Op.String()
		case *ast.CallExpr:
			return "call " + callee(x)
		case *ast.IndexExpr:
			return "index"
		case *ast.KeyValueExpr:
			if x.Key == l {
				return "map key"
			}
			if id, ok := x.Key.(*ast.Ident); ok {
				return "field " + id.Name
			}
			return "map value"
		case *ast.CompositeLit:
			return "list"
		case *ast.CaseClause:
			return "case"
		case *ast.ReturnStmt:
			return "return"
		case *ast.AssignStmt:
			return "assign"
		case *ast.ValueSpec:
			return "var"
		}
	}
	return "other"
}
