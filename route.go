package wayfinder

import (
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/web"
)

// verbs are the HTTP methods Wayfinder's runtime knows, in the order a route
// that answers every method lists them, as Laravel's Route::any.
var verbs = []string{"get", "head", "post", "put", "patch", "delete", "options", "query"}

// anyVerbs are the methods of a route that answers every method.
var anyVerbs = []string{"get", "head", "post", "put", "patch", "delete", "options"}

// A route is a registered route as Wayfinder generates it.
type route struct {
	// name is the route's name, or "" when it has none that Wayfinder exports.
	name string
	// uri is the URL the generated definition holds, with the domain and
	// the base path of APP_URL, such as "/posts/{post}".
	uri    string
	params []param
	// verbs are the route's methods, lowercase, as "get" and "head".
	verbs []string
	// action is the route's handler as route:list names it, such as
	// "app/handlers/posts.Show", or "inertia About".
	action string
	// handler is the handler's function, when it is a named one.
	handler *symbol
}

// A param is one of a route's parameters, from its domain or its path.
type param struct {
	name string
	// key is the field the parameter binds by, as slug in {post:slug}.
	key      string
	optional bool
	// placeholder is the parameter as the definition's URL writes it, such
	// as "{post}", "{page?}", or "{path...}".
	placeholder string
}

// safeName returns the parameter's name as a JavaScript variable.
func (p param) safeName() string {
	return safeName(p.name, "Param")
}

var placeholder = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)(?::([A-Za-z_][A-Za-z0-9_]*))?(\?|\.\.\.)?\}`)

// newRoute returns r as Wayfinder generates it, with base, the path of
// APP_URL, before its path. It returns false for a route that no frontend
// can call: a fallback without a name, or one whose methods aren't HTTP
// methods the runtime knows.
func newRoute(r web.Route, base string) (*route, bool) {
	answered := anyVerbs
	if len(r.Methods) > 0 {
		answered = nil
		for _, method := range r.Methods {
			if verb := strings.ToLower(method); slices.Contains(verbs, verb) && !slices.Contains(answered, verb) {
				answered = append(answered, verb)
			}
		}
	}
	if len(answered) == 0 {
		return nil, false
	}
	if r.Name == "" && len(r.Methods) == 0 && strings.HasSuffix(r.URI, "{fallback...}") {
		return nil, false
	}

	rt := &route{name: routeName(r.Name), verbs: answered, action: r.Handler}
	if !r.Standard {
		rt.handler = parseSymbol(r.Handler)
	}

	var domain, path string
	domain, rt.params = parseParams(r.Domain, rt.params)
	path, rt.params = parseParams(r.URI, rt.params)

	uri := "/" + strings.TrimLeft(path, "/")
	if base != "" {
		uri = base + uri
	}
	if domain != "" {
		uri = "//" + domain + uri
	}
	if uri != "/" {
		uri = strings.TrimRight(uri, "/")
	}
	rt.uri = uri

	return rt, true
}

// parseParams returns pattern with its parameters written as the
// definition's URL writes them, and params with pattern's added.
func parseParams(pattern string, params []param) (string, []param) {
	written := placeholder.ReplaceAllStringFunc(pattern, func(match string) string {
		groups := placeholder.FindStringSubmatch(match)
		p := param{name: groups[1], key: groups[2], optional: groups[3] == "?"}
		p.placeholder = "{" + p.name + groups[3] + "}"
		params = append(params, p)

		return p.placeholder
	})

	return written, params
}

// routeName returns the name Wayfinder exports a route under, or "" for
// none: a name that ends in a dot is a group's prefix, not a route's name.
func routeName(name string) string {
	if name == "" || strings.HasSuffix(name, ".") || strings.HasPrefix(name, "generated::") {
		return ""
	}
	if strings.Contains(name, "::") {
		return "namespaced." + strings.ReplaceAll(name, "::", ".")
	}

	return name
}

// keyVerbs returns the methods that key the route in a dictionary of the
// routes that share a URI, without the HEAD that comes with every GET.
func (rt *route) keyVerbs() []string {
	if !slices.Contains(rt.verbs, "get") {
		return rt.verbs
	}

	return slices.DeleteFunc(slices.Clone(rt.verbs), func(verb string) bool { return verb == "head" })
}

// hasOptional reports whether any of the route's parameters are optional.
func (rt *route) hasOptional() bool {
	return slices.ContainsFunc(rt.params, func(p param) bool { return p.optional })
}

// allOptional reports whether every one of the route's parameters is.
func (rt *route) allOptional() bool {
	return !slices.ContainsFunc(rt.params, func(p param) bool { return !p.optional })
}

// A symbol is a handler that is a named function or method, as
// "app/handlers/posts.Show" or "example.com/billing.(*Billing).Invoices".
type symbol struct {
	// pkg is the function's package path, such as "app/handlers/posts".
	pkg string
	// receiver is the method's type, without its pointer or type
	// arguments, or "" for a function.
	receiver string
	// function is the function or method's name.
	function string
}

// String returns the symbol as Go writes it.
func (s symbol) String() string {
	if s.receiver != "" {
		return s.pkg + "." + s.receiver + "." + s.function
	}

	return s.pkg + "." + s.function
}

var (
	goIdentifier = regexp.MustCompile(`^[\p{L}_][\p{L}\p{Nd}_]*$`)
	closure      = regexp.MustCompile(`^func\d+$`)
	typeArgs     = regexp.MustCompile(`\[[^\[\]]*\]`)
)

// parseSymbol returns the function a route's handler names, or nil when the
// handler isn't a named function: a function literal ("app/routes.Web.func1"),
// a view, Inertia or redirect route ("inertia About"), or one of the
// framework's own.
func parseSymbol(action string) *symbol {
	if action == "" || strings.ContainsAny(action, " \t") || strings.HasPrefix(action, "*") {
		return nil
	}
	// Generic functions and receivers are named with their type arguments,
	// as (*Fortify[...]).login.
	for typeArgs.MatchString(action) {
		action = typeArgs.ReplaceAllString(action, "")
	}

	slash := strings.LastIndex(action, "/")
	dir, rest := action[:slash+1], action[slash+1:]
	pkgName, tail, ok := strings.Cut(rest, ".")
	if !ok || pkgName == "" {
		return nil
	}

	s := &symbol{pkg: dir + pkgName}
	if strings.HasPrefix(tail, "(") {
		receiver, method, ok := strings.Cut(tail[1:], ").")
		if !ok {
			return nil
		}
		s.receiver, s.function = strings.TrimPrefix(receiver, "*"), method
	} else {
		parts := strings.Split(tail, ".")
		switch len(parts) {
		case 1:
			s.function = parts[0]
		case 2:
			s.receiver, s.function = parts[0], parts[1]
		default:
			return nil
		}
	}

	if !goIdentifier.MatchString(s.function) || closure.MatchString(s.function) && s.receiver != "" ||
		s.receiver != "" && !goIdentifier.MatchString(s.receiver) {
		return nil
	}
	if s.pkg == "go.laravel.com" || strings.HasPrefix(s.pkg, "go.laravel.com/") {
		return nil
	}

	return s
}

// segments returns the directories of the symbol's actions: its package's
// path, then its receiver's type.
func (s symbol) segments() []string {
	segments := strings.Split(s.pkg, "/")
	if s.receiver != "" {
		segments = append(segments, s.receiver)
	}

	return segments
}
