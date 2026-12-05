package wayfinder

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	_ "embed"

	"go.laravel.com/web"
)

//go:embed resources/wayfinder.ts
var runtime string

// The directories Wayfinder generates under its path.
const (
	// RuntimeDir holds index.ts, the helpers every generated file imports.
	RuntimeDir = "wayfinder"
	// ActionsDir holds the functions of the handlers, by package.
	ActionsDir = "actions"
	// RoutesDir holds the functions of the named routes, by name.
	RoutesDir = "routes"
)

// Options choose what [Generate] generates.
type Options struct {
	// SkipActions leaves out the actions directory.
	SkipActions bool
	// SkipRoutes leaves out the routes directory.
	SkipRoutes bool
	// WithForm adds a form variant to every function, for the attributes of
	// a <form>.
	WithForm bool
	// URL is the application's URL, as APP_URL. Its path, if any, starts
	// every route's URL, as /app for https://example.com/app.
	URL string
	// Source is the directory of the application's go.mod, or one below it,
	// so docblocks can name the file and line of each handler. Empty leaves
	// them out.
	Source string
}

// Output is what [Generate] generated.
type Output struct {
	// Files maps each file's path, relative to the generated directories'
	// parent and with forward slashes, to its contents, as
	// "actions/app/handlers/posts/index.ts".
	Files map[string]string
	// Dirs are the directories that Output generated whole, so that
	// [Output.Write] deletes the files in them that it no longer has.
	Dirs []string
}

// Generate returns the TypeScript of routes, as Wayfinder's
// wayfinder:generate command writes it: the runtime in wayfinder/, a
// function for each handler in actions/, and one for each named route in
// routes/.
func Generate(routes []web.Route, options Options) (*Output, error) {
	base, err := basePath(options.URL)
	if err != nil {
		return nil, err
	}

	var parsed []*route
	for _, r := range routes {
		if rt, ok := newRoute(r, base); ok {
			parsed = append(parsed, rt)
		}
	}

	out := &Output{Files: map[string]string{RuntimeDir + "/index.ts": runtime}}
	r := &renderer{withForm: options.WithForm, sources: newSources(options.Source)}

	if !options.SkipActions {
		tree := newNode(nil)
		for _, rt := range parsed {
			if rt.handler != nil {
				tree.at(rt.handler.segments()).add(lowerCamel(rt.handler.function), rt)
			}
		}
		tree.write(out, ActionsDir, r)
		out.Dirs = append(out.Dirs, ActionsDir)
	}

	if !options.SkipRoutes {
		tree := newNode(nil)
		for _, rt := range parsed {
			if rt.name == "" {
				continue
			}
			parts := strings.Split(rt.name, ".")
			tree.at(parts[:len(parts)-1]).add(parts[len(parts)-1], rt)
		}
		tree.write(out, RoutesDir, r)
		out.Dirs = append(out.Dirs, RoutesDir)
	}

	return out, nil
}

// basePath returns the path of the application's URL, without a trailing
// slash, or "" when it is the root.
func basePath(appURL string) (string, error) {
	if appURL == "" {
		return "", nil
	}
	if strings.HasPrefix(appURL, "//") {
		appURL = "http:" + appURL
	}
	parsed, err := url.Parse(appURL)
	if err != nil {
		return "", fmt.Errorf("wayfinder: the application's URL %q doesn't parse: %w", appURL, err)
	}

	base := "/" + strings.Trim(parsed.Path, "/")
	if base == "/" {
		return "", nil
	}

	return base, nil
}

// A node is one directory of the generated tree, written as its index.ts:
// the functions of the routes it holds, and an object of those and of its
// children's, which is its default export.
type node struct {
	segments []string
	// keys are the names of the node's leaves and children, in the order
	// their routes were registered. A name may be both.
	keys     []string
	leaves   map[string][]*route
	children map[string]*node
}

func newNode(segments []string) *node {
	return &node{segments: segments, leaves: map[string][]*route{}, children: map[string]*node{}}
}

// at returns the node at segments below n, adding the nodes on the way.
func (n *node) at(segments []string) *node {
	current := n
	for _, segment := range segments {
		child, ok := current.children[segment]
		if !ok {
			child = newNode(append(slices.Clone(current.segments), segment))
			current.children[segment] = child
			current.addKey(segment)
		}
		current = child
	}

	return current
}

// add adds a route to the leaf named key.
func (n *node) add(key string, rt *route) {
	n.addKey(key)
	n.leaves[key] = append(n.leaves[key], rt)
}

func (n *node) addKey(key string) {
	if !slices.Contains(n.keys, key) {
		n.keys = append(n.keys, key)
	}
}

// write adds the files of n and the nodes below it to out, under dir.
func (n *node) write(out *Output, dir string, r *renderer) {
	// The root of a tree is written only for its own leaves, as top-level
	// route names: it has no name to export an object of its children under.
	if len(n.segments) > 0 || len(n.leaves) > 0 {
		out.Files[path.Join(append(append([]string{dir}, n.segments...), "index.ts")...)] = n.render(r)
	}
	for _, key := range n.keys {
		if child, ok := n.children[key]; ok {
			child.write(out, dir, r)
		}
	}
}

// render returns n's index.ts.
func (n *node) render(r *renderer) string {
	var leaves []string
	var blocks []string
	declared := map[string]bool{}
	hasParams, hasOptional := false, false
	for _, key := range n.keys {
		routes, ok := n.leaves[key]
		if !ok {
			continue
		}
		leaves = append(leaves, key)

		method := safeName(key, "Method")
		declared[method] = true
		if len(routes) == 1 {
			blocks = append(blocks, r.method(routes[0], method, true))
		} else {
			blocks = append(blocks, r.multiMethod(routes, method, key, true))
		}
		for _, rt := range routes {
			hasParams = hasParams || len(rt.params) > 0
			hasOptional = hasOptional || rt.hasOptional()
		}
	}

	var imports []string
	if len(leaves) > 0 {
		helpers := []string{"queryParams", "type RouteQueryOptions", "type RouteDefinition"}
		if r.withForm {
			helpers = append(helpers, "type RouteFormDefinition")
		}
		if hasParams {
			helpers = append(helpers, "applyUrlDefaults")
		}
		if hasOptional {
			helpers = append(helpers, "validateParameters")
		}
		imports = append(imports, "import { "+strings.Join(helpers, ", ")+" } from "+quote(strings.Repeat("../", len(n.segments)+1)+RuntimeDir))
	}

	// The barrel: every leaf and child under its name. A child named like a
	// leaf of this file is imported under another name, and merged with it.
	type entry struct{ key, variable, alias string }
	var entries []entry
	root := len(n.segments) == 0
	for _, key := range n.keys {
		variable := safeName(key, "Method")
		alias := variable
		if _, ok := n.children[key]; ok && !root {
			if declared[variable] {
				alias = variable + upperFirst(hash(variable)[:6])
			}
			from := "./" + key
			if key == "index" {
				// "./index" would import this file itself.
				from = "./index/index"
			}
			imports = append(imports, "import "+alias+" from "+quote(from))
		}
		entries = append(entries, entry{key: key, variable: variable, alias: alias})
	}

	var b strings.Builder
	if len(imports) > 0 {
		b.WriteString(strings.Join(imports, "\n") + "\n\n")
	}
	if len(blocks) > 0 {
		b.WriteString(strings.Join(blocks, "\n\n") + "\n")
	}

	// The root of a tree has no name to export its object under, as
	// Wayfinder writes no barrel for it.
	if !root {
		export := safeName(n.segments[len(n.segments)-1], "Method")
		taken := map[string]bool{}
		for _, e := range entries {
			taken[e.variable], taken[e.alias] = true, true
		}
		if taken[export] {
			namespace := export + "Namespace"
			export = safeName(namespace, "Method")
			for i := 2; taken[export]; i++ {
				export = safeName(fmt.Sprintf("%s%d", namespace, i), "Method")
			}
		}

		if len(blocks) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("const " + export + " = {\n")
		for _, e := range entries {
			key := e.key
			if strings.Contains(key, "-") {
				key = camel(key)
			}
			b.WriteString("    " + objectKey(key) + ": Object.assign(" + e.variable + ", " + e.alias + "),\n")
		}
		b.WriteString("}\n\n")
		b.WriteString("export default " + export + "\n")
	}

	return b.String()
}

// Write writes the files to dir, leaving those whose contents haven't
// changed untouched, so a watcher sees only real changes. It deletes the
// files of o's directories that o no longer has, and directories left empty.
func (o *Output) Write(dir string) error {
	var problems []error
	paths := slices.Sorted(func(yield func(string) bool) {
		for p := range o.Files {
			if !yield(p) {
				return
			}
		}
	})
	for _, p := range paths {
		if err := writeIfChanged(filepath.Join(dir, filepath.FromSlash(p)), o.Files[p]); err != nil {
			problems = append(problems, err)
		}
	}

	for _, generated := range o.Dirs {
		if err := o.prune(dir, generated); err != nil {
			problems = append(problems, err)
		}
	}

	return errors.Join(problems...)
}

func writeIfChanged(file, contents string) error {
	if existing, err := os.ReadFile(file); err == nil && bytes.Equal(existing, []byte(contents)) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}

	// Write the file whole, so a bundler watching it never reads half of it.
	tmp, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".*")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(contents); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())

		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())

		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		os.Remove(tmp.Name())

		return err
	}

	return os.Rename(tmp.Name(), file)
}

// prune deletes the files under dir/generated that o doesn't have, then the
// directories left empty.
func (o *Output) prune(dir, generated string) error {
	root := filepath.Join(dir, generated)
	if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	var dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, p)

			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if _, ok := o.Files[filepath.ToSlash(rel)]; !ok {
			return os.Remove(p)
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Deepest first, so a parent is empty once its children are gone.
	slices.Reverse(dirs)
	for _, d := range dirs {
		if entries, err := os.ReadDir(d); err == nil && len(entries) == 0 {
			if err := os.Remove(d); err != nil {
				return err
			}
		}
	}

	return nil
}
