package wayfinder

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// sources finds where the application's handlers are declared, for the
// @see lines of their docblocks. It knows the packages of the module whose
// go.mod is in root or above it, and nothing of other modules.
type sources struct {
	root   string
	module string
	// declared maps a package's path to its functions' positions, keyed by
	// "Function" or "Receiver.Method".
	declared map[string]map[string]string
}

// newSources returns the sources of the module at or above dir.
func newSources(dir string) *sources {
	s := &sources{declared: map[string]map[string]string{}}
	if dir == "" {
		return s
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return s
	}

	for {
		if module := modulePath(filepath.Join(dir, "go.mod")); module != "" {
			s.root, s.module = dir, module

			return s
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return s
		}
		dir = parent
	}
}

// modulePath returns the module path a go.mod declares, or "".
func modulePath(goMod string) string {
	f, err := os.Open(goMod)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if rest, ok := strings.CutPrefix(line, "module"); ok && rest != "" && (rest[0] == ' ' || rest[0] == '\t') {
			path := strings.TrimSpace(rest)
			if unquoted, err := strconv.Unquote(path); err == nil {
				path = unquoted
			}

			return path
		}
	}

	return ""
}

// find returns where s is declared, as "handlers/posts/posts.go:12", or ""
// when it isn't in the module.
func (src *sources) find(s symbol) string {
	if src.module == "" {
		return ""
	}
	rel, ok := strings.CutPrefix(s.pkg, src.module)
	if !ok || rel != "" && rel[0] != '/' {
		return ""
	}

	declared, ok := src.declared[s.pkg]
	if !ok {
		declared = src.parse(filepath.Join(src.root, filepath.FromSlash(strings.TrimPrefix(rel, "/"))))
		src.declared[s.pkg] = declared
	}

	key := s.function
	if s.receiver != "" {
		key = s.receiver + "." + s.function
	}

	return declared[key]
}

// parse returns the positions of the functions declared in the package in
// dir, without its tests.
func (src *sources) parse(dir string) map[string]string {
	declared := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return declared
	}

	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			key := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				key = receiverName(fn.Recv.List[0].Type) + "." + key
			}

			position := fset.Position(fn.Pos())
			path, err := filepath.Rel(src.root, position.Filename)
			if err != nil {
				path = position.Filename
			}
			declared[key] = filepath.ToSlash(path) + ":" + strconv.Itoa(position.Line)
		}
	}

	return declared
}

// receiverName returns the name of a method's receiver type, without its
// pointer or type parameters.
func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.IndexExpr:
		return receiverName(t.X)
	case *ast.IndexListExpr:
		return receiverName(t.X)
	case *ast.ParenExpr:
		return receiverName(t.X)
	case *ast.Ident:
		return t.Name
	}

	return ""
}
