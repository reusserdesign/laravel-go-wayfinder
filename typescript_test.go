package wayfinder

import (
	"testing"

	"go.laravel.com/web"
)

func TestSafeNamesAreJavaScriptVariables(t *testing.T) {
	tests := []struct{ name, suffix, want string }{
		{"show", "Method", "show"},
		{"delete", "Method", "deleteMethod"},
		{"import", "Method", "importMethod"},
		{"export", "Param", "exportParam"},
		{"two-factor", "Method", "twoFactor"},
		{"my-package_name", "Method", "myPackageName"},
		{"2fa", "Method", "method2fa"},
		{"invalid js name", "Method", "invalid_js_name"},
		{"github.com", "Method", "github_com"},
		{"$store", "Method", "$store"},
	}

	for _, test := range tests {
		if got := safeName(test.name, test.suffix); got != test.want {
			t.Errorf("safeName(%q, %q) = %q, want %q", test.name, test.suffix, got, test.want)
		}
	}
}

func TestGoNamesBecomeLowerCamelCase(t *testing.T) {
	tests := map[string]string{
		"Show":       "show",
		"show":       "show",
		"ShowPDF":    "showPDF",
		"HTMLExport": "htmlExport",
		"ID":         "id",
		"URL":        "url",
		"X":          "x",
		"Éclair":     "éclair",
	}

	for name, want := range tests {
		if got := lowerCamel(name); got != want {
			t.Errorf("lowerCamel(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestObjectKeysAreQuotedWhenTheyMustBe(t *testing.T) {
	tests := map[string]string{
		"posts":      "posts",
		"$posts":     "$posts",
		"2":          "2",
		"2fa":        "'2fa'",
		"github.com": "'github.com'",
		"it's":       `'it\'s'`,
		"02":         "'02'",
	}

	for key, want := range tests {
		if got := objectKey(key); got != want {
			t.Errorf("objectKey(%q) = %s, want %s", key, got, want)
		}
	}
}

func TestStringsAreQuotedForJavaScript(t *testing.T) {
	if got, want := quote("a'b\\c\nd\u2028"), `'a\'b\\c\nd\u2028'`; got != want {
		t.Errorf("quote = %s, want %s", got, want)
	}
}

func TestHandlerNamesBecomeSymbols(t *testing.T) {
	tests := []struct {
		action string
		want   *symbol
	}{
		{"app/handlers/posts.Show", &symbol{pkg: "app/handlers/posts", function: "Show"}},
		{"app.Home", &symbol{pkg: "app", function: "Home"}},
		{"example.com/shop/handlers.(*Cart).Add", &symbol{pkg: "example.com/shop/handlers", receiver: "Cart", function: "Add"}},
		{"example.com/shop/handlers.Cart.Add", &symbol{pkg: "example.com/shop/handlers", receiver: "Cart", function: "Add"}},
		{"github.com/acme/fortify.(*Fortify[...]).login", &symbol{pkg: "github.com/acme/fortify", receiver: "Fortify", function: "login"}},
		{"app/handlers.Generic[...]", &symbol{pkg: "app/handlers", function: "Generic"}},
		{"app/routes.Web.func1", nil},
		{"app/routes.Web.func1.2", nil},
		{"app/handlers.(*Cart).Add.func3", nil},
		{"app/handlers.glob..func1", nil},
		{"app/handlers.init.func1", nil},
		{"view", nil},
		{"inertia About", nil},
		{"redirect to /new", nil},
		{"*http.ServeMux", nil},
		{"go.laravel.com.notFound", nil},
		{"go.laravel.com/workflow.accept", nil},
		{"", nil},
	}

	for _, test := range tests {
		got := parseSymbol(test.action)
		switch {
		case got == nil && test.want == nil:
		case got == nil || test.want == nil || *got != *test.want:
			t.Errorf("parseSymbol(%q) = %+v, want %+v", test.action, got, test.want)
		}
	}
}

func TestRoutesParseTheirParameters(t *testing.T) {
	rt, ok := newRoute(web.Route{
		URI:     "/teams/{team}/posts/{post:slug}/{page?}",
		Domain:  "{account}.example.com",
		Methods: []string{"GET", "HEAD"},
	}, "/app")
	if !ok {
		t.Fatal("the route was skipped")
	}

	if want := "//{account}.example.com/app/teams/{team}/posts/{post}/{page?}"; rt.uri != want {
		t.Errorf("uri = %q, want %q", rt.uri, want)
	}
	want := []param{
		{name: "account", placeholder: "{account}"},
		{name: "team", placeholder: "{team}"},
		{name: "post", key: "slug", placeholder: "{post}"},
		{name: "page", optional: true, placeholder: "{page?}"},
	}
	if len(rt.params) != len(want) {
		t.Fatalf("params = %+v, want %+v", rt.params, want)
	}
	for i := range want {
		if rt.params[i] != want[i] {
			t.Errorf("params[%d] = %+v, want %+v", i, rt.params[i], want[i])
		}
	}
}

func TestRoutesTheRuntimeCantCallAreSkipped(t *testing.T) {
	skipped := []web.Route{
		{URI: "/{fallback...}", Handler: "app/routes.NotFound"},
		{URI: "/api/{fallback...}", Handler: "go.laravel.com.notFound"},
		{URI: "/dav", Methods: []string{"PROPFIND"}},
	}
	for _, r := range skipped {
		if _, ok := newRoute(r, ""); ok {
			t.Errorf("%+v wasn't skipped", r)
		}
	}

	if rt, ok := newRoute(web.Route{URI: "/storage/{fallback...}", Name: "storage.local"}, ""); !ok {
		t.Error("a named fallback was skipped")
	} else if len(rt.verbs) != len(anyVerbs) {
		t.Errorf("verbs = %v, want every verb", rt.verbs)
	}
}

func TestRouteNamesAreNormalized(t *testing.T) {
	tests := map[string]string{
		"posts.show":        "posts.show",
		"admin.":            "",
		"generated::abc123": "",
		"my-package::index": "namespaced.my-package.index",
		"":                  "",
	}

	for name, want := range tests {
		if got := routeName(name); got != want {
			t.Errorf("routeName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestTheBasePathComesFromTheApplicationsURL(t *testing.T) {
	tests := map[string]string{
		"":                          "",
		"http://localhost":          "",
		"https://example.com/":      "",
		"https://example.com/app":   "/app",
		"https://example.com/a/b/":  "/a/b",
		"//example.com/sub":         "/sub",
		"http://localhost:8000/dev": "/dev",
	}

	for appURL, want := range tests {
		got, err := basePath(appURL)
		if err != nil || got != want {
			t.Errorf("basePath(%q) = %q, %v; want %q", appURL, got, err, want)
		}
	}
}
