package wayfinder

import (
	"encoding/hex"
	"hash/fnv"
	"strconv"
	"strings"
)

// paramTypes is the TypeScript type of a parameter's value. Go handlers read
// parameters as strings, so a frontend may pass a string or a number.
const paramTypes = "string | number"

// renderer writes the TypeScript of routes, as Wayfinder's templates do.
type renderer struct {
	withForm bool
	sources  *sources
}

// names are the variables a generated function uses, renamed when the
// function itself is named after one of them, as Wayfinder's safeParamNames.
type names struct {
	args, options, parsedArgs string
}

func namesFor(method string) names {
	n := names{args: "args", options: "options", parsedArgs: "parsedArgs"}
	switch method {
	case "args":
		n.args = "routeArgs"
	case "options":
		n.options = "routeOptions"
	case "parsedArgs":
		n.parsedArgs = "routeParsedArgs"
	}

	return n
}

// docblock returns the comment above each of a route's functions: the
// handler, where it is declared, and the route's URL.
func (r *renderer) docblock(rt *route) string {
	var b strings.Builder
	b.WriteString("/**\n")
	if rt.handler != nil {
		b.WriteString(" * @see " + rt.handler.String() + "\n")
		if at := r.sources.find(*rt.handler); at != "" {
			b.WriteString(" * @see " + at + "\n")
		}
	} else if rt.action != "" {
		b.WriteString(" * @see " + rt.action + "\n")
	}
	b.WriteString(" * @route " + quote(rt.uri) + "\n")
	b.WriteString(" */")

	return b.String()
}

// arguments returns a route function's parameter list. A route with one
// parameter takes its value, an object, or a tuple; one with several takes
// an object or a tuple; and every function takes the query options last.
func arguments(rt *route, n names) string {
	options := n.options + "?: RouteQueryOptions"
	if len(rt.params) == 0 {
		return options
	}

	keyed := func(p param) string {
		if p.key == "" {
			return paramTypes
		}

		return paramTypes + " | { " + p.key + ": " + paramTypes + " }"
	}

	object := make([]string, len(rt.params))
	tuple := make([]string, len(rt.params))
	for i, p := range rt.params {
		optional := ""
		if p.optional {
			optional = "?"
		}
		object[i] = p.name + optional + ": " + keyed(p)
		tuple[i] = p.safeName() + ": " + keyed(p)
	}

	optional := ""
	if rt.allOptional() {
		optional = "?"
	}
	args := n.args + optional + ": { " + strings.Join(object, ", ") + " } | [" + strings.Join(tuple, ", ") + "]"
	if len(rt.params) == 1 {
		args += " | " + keyed(rt.params[0])
	}

	return args + ", " + options
}

// method returns the functions of one route, named method: the function
// itself, its definition, url, a function for each verb, and with forms, the
// form functions.
func (r *renderer) method(rt *route, method string, export bool) string {
	n := namesFor(method)
	doc := r.docblock(rt)
	args := arguments(rt, n)
	call := n.options
	if len(rt.params) > 0 {
		call = n.args + ", " + n.options
	}
	first := rt.verbs[0]

	var b strings.Builder
	b.WriteString(doc + "\n")
	if export {
		b.WriteString("export ")
	}
	b.WriteString("const " + method + " = (" + args + "): RouteDefinition<" + quote(first) + "> => ({\n")
	b.WriteString("    url: " + method + ".url(" + call + "),\n")
	b.WriteString("    method: " + quote(first) + ",\n")
	b.WriteString("})\n\n")

	methods := verbList(rt.verbs)
	b.WriteString(method + ".definition = {\n")
	b.WriteString("    methods: " + methods + ",\n")
	b.WriteString("    url: " + quote(rt.uri) + ",\n")
	b.WriteString("} satisfies RouteDefinition<" + methods + ">\n\n")

	b.WriteString(doc + "\n")
	b.WriteString(method + ".url = (" + args + ") => {\n")
	b.WriteString(urlBody(rt, method, n))
	b.WriteString("}\n")

	for _, verb := range rt.verbs {
		b.WriteString("\n" + doc + "\n")
		b.WriteString(method + "." + verb + " = (" + args + "): RouteDefinition<" + quote(verb) + "> => ({\n")
		b.WriteString("    url: " + method + ".url(" + call + "),\n")
		b.WriteString("    method: " + quote(verb) + ",\n")
		b.WriteString("})\n")
	}

	if r.withForm {
		form := method + "Form"
		b.WriteString("\n" + doc + "\n")
		b.WriteString("const " + form + " = (" + args + "): RouteFormDefinition<" + quote(formMethod(first)) + "> => ({\n")
		b.WriteString(formAction(rt, method, first, n))
		b.WriteString("    method: " + quote(formMethod(first)) + ",\n")
		b.WriteString("})\n")

		for _, verb := range rt.verbs {
			b.WriteString("\n" + doc + "\n")
			b.WriteString(form + "." + verb + " = (" + args + "): RouteFormDefinition<" + quote(formMethod(verb)) + "> => ({\n")
			b.WriteString(formAction(rt, method, verb, n))
			b.WriteString("    method: " + quote(formMethod(verb)) + ",\n")
			b.WriteString("})\n")
		}

		b.WriteString("\n" + method + ".form = " + form + "\n")
	}

	return strings.TrimSuffix(b.String(), "\n")
}

// urlBody returns the body of a route's url function, which fills its
// parameters into the definition's URL and adds the query.
func urlBody(rt *route, method string, n names) string {
	if len(rt.params) == 0 {
		return "    return " + method + ".definition.url + queryParams(" + n.options + ")\n"
	}

	var b strings.Builder
	a := n.args
	if len(rt.params) == 1 {
		p := rt.params[0]
		b.WriteString("    if (typeof " + a + " === 'string' || typeof " + a + " === 'number') {\n")
		b.WriteString("        " + a + " = { " + p.name + ": " + a + " }\n")
		b.WriteString("    }\n\n")
		if p.key != "" {
			b.WriteString("    if (typeof " + a + " === 'object' && !Array.isArray(" + a + ") && " + quote(p.key) + " in " + a + ") {\n")
			b.WriteString("        " + a + " = { " + p.name + ": " + a + "." + p.key + " }\n")
			b.WriteString("    }\n\n")
		}
	}

	b.WriteString("    if (Array.isArray(" + a + ")) {\n")
	b.WriteString("        " + a + " = {\n")
	for i, p := range rt.params {
		b.WriteString("            " + p.name + ": " + a + "[" + strconv.Itoa(i) + "],\n")
	}
	b.WriteString("        }\n")
	b.WriteString("    }\n\n")
	b.WriteString("    " + a + " = applyUrlDefaults(" + a + ")\n\n")

	if rt.hasOptional() {
		b.WriteString("    validateParameters(" + a + ", [\n")
		for _, p := range rt.params {
			if p.optional {
				b.WriteString("        " + strconv.Quote(p.name) + ",\n")
			}
		}
		b.WriteString("    ])\n\n")
	}

	maybe := ""
	if rt.allOptional() {
		maybe = "?"
	}
	b.WriteString("    const " + n.parsedArgs + " = {\n")
	for _, p := range rt.params {
		if p.key != "" {
			b.WriteString("        " + p.name + ": typeof " + a + maybe + "." + p.name + " === 'object'\n")
			b.WriteString("            ? " + a + "." + p.name + "." + p.key + "\n")
			b.WriteString("            : " + a + maybe + "." + p.name + ",\n")
			continue
		}
		b.WriteString("        " + p.name + ": " + a + maybe + "." + p.name + ",\n")
	}
	b.WriteString("    }\n\n")

	b.WriteString("    return " + method + ".definition.url\n")
	for _, p := range rt.params {
		value := n.parsedArgs + "." + p.name + ".toString()"
		if p.optional {
			value = n.parsedArgs + "." + p.name + "?.toString() ?? ''"
		}
		b.WriteString("            .replace(" + quote(p.placeholder) + ", " + value + ")\n")
	}
	b.WriteString("            .replace(/\\/+$/, '') + queryParams(" + n.options + ")\n")

	return b.String()
}

// formAction returns a form function's action. A form can only GET or POST,
// so another verb is spoofed with a _method query parameter.
func formAction(rt *route, method, verb string, n names) string {
	call := ""
	if len(rt.params) > 0 {
		call = n.args + ", "
	}
	if formMethod(verb) == verb {
		return "    action: " + method + ".url(" + call + n.options + "),\n"
	}

	o := n.options
	var b strings.Builder
	b.WriteString("    action: " + method + ".url(" + call + "{\n")
	b.WriteString("        [" + o + "?.mergeQuery ? 'mergeQuery' : 'query']: {\n")
	b.WriteString("            _method: " + quote(strings.ToUpper(verb)) + ",\n")
	b.WriteString("            ...(" + o + "?.query ?? " + o + "?.mergeQuery ?? {}),\n")
	b.WriteString("        }\n")
	b.WriteString("    }),\n")

	return b.String()
}

// formMethod returns the method of a form that calls verb.
func formMethod(verb string) string {
	switch verb {
	case "get", "head", "options":
		return "get"
	}

	return "post"
}

// verbList returns verbs as a JSON array, as ["get","head"].
func verbList(verbs []string) string {
	quoted := make([]string, len(verbs))
	for i, verb := range verbs {
		quoted[i] = strconv.Quote(verb)
	}

	return "[" + strings.Join(quoted, ",") + "]"
}

// multiMethod returns the export of several routes that share a handler: a
// dictionary of their functions, keyed by URI, or by verbs and URI where two
// routes share a URI.
func (r *renderer) multiMethod(routes []*route, method, original string, export bool) string {
	uris := map[string]int{}
	for _, rt := range routes {
		uris[rt.uri]++
	}

	var blocks []string
	var entries []string
	for _, rt := range routes {
		key := rt.uri
		if uris[rt.uri] > 1 {
			key = strings.Join(rt.keyVerbs(), "|") + " " + rt.uri
		}
		temp := method + hash(key)
		blocks = append(blocks, r.method(rt, temp, false))
		entries = append(entries, "    "+quote(key)+": "+temp+",")
	}

	handler := original
	if routes[0].handler != nil {
		handler = routes[0].handler.String()
	}

	var b strings.Builder
	b.WriteString(strings.Join(blocks, "\n\n") + "\n\n")
	b.WriteString("/**\n")
	b.WriteString(" * Multiple routes resolve to " + handler + ", so this export is a\n")
	b.WriteString(" * dictionary keyed by URI rather than a callable, with the verbs prefixed where two routes share a URI.\n")
	b.WriteString(" * Call a specific route with `" + method + "['<key>'](...)`, or import the route by name from your\n")
	b.WriteString(" * generated `routes/` directory.\n")
	b.WriteString(" */\n")
	if export {
		b.WriteString("export ")
	}
	b.WriteString("const " + method + " = {\n")
	b.WriteString(strings.Join(entries, "\n") + "\n")
	b.WriteString("}")

	return b.String()
}

// hash returns a stable hexadecimal hash of s, for names that must not
// collide.
func hash(s string) string {
	h := fnv.New128a()
	h.Write([]byte(s))

	return hex.EncodeToString(h.Sum(nil))
}
