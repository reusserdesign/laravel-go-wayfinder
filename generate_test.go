package wayfinder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/web"

	wayfinder "github.com/reusserdesign/laravel-go-wayfinder"
)

func generated(t *testing.T, routes []web.Route, options wayfinder.Options) *wayfinder.Output {
	t.Helper()

	out, err := wayfinder.Generate(routes, options)
	if err != nil {
		t.Fatal(err)
	}

	return out
}

func file(t *testing.T, out *wayfinder.Output, path string) string {
	t.Helper()

	contents, ok := out.Files[path]
	if !ok {
		var have []string
		for p := range out.Files {
			have = append(have, p)
		}
		t.Fatalf("no %s among %v", path, have)
	}

	return contents
}

func TestTheRuntimeIsWayfinders(t *testing.T) {
	out := generated(t, nil, wayfinder.Options{})

	assertContains(t, file(t, out, "wayfinder/index.ts"),
		"export const queryParams",
		"export const setUrlDefaults",
		"export const addUrlDefault",
		"export const applyUrlDefaults",
		"export const validateParameters",
		"export type RouteDefinition",
		"export type RouteFormDefinition",
		`"get" | "post" | "put" | "delete" | "patch" | "head" | "options" | "query"`,
	)
	if len(out.Dirs) != 2 {
		t.Errorf("Dirs = %v, want actions and routes", out.Dirs)
	}
}

func TestAFunctionTakesItsParametersInEveryShape(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "posts.show", URI: "/posts/{post}", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers/posts.Show"},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/posts/index.ts"),
		"import { queryParams, type RouteQueryOptions, type RouteDefinition, applyUrlDefaults } from '../../wayfinder'",
		" * @see app/handlers/posts.Show\n * @route '/posts/{post}'\n */",
		"export const show = (args: { post: string | number } | [post: string | number] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({\n    url: show.url(args, options),\n    method: 'get',\n})",
		"show.definition = {\n    methods: [\"get\",\"head\"],\n    url: '/posts/{post}',\n} satisfies RouteDefinition<[\"get\",\"head\"]>",
		"    if (typeof args === 'string' || typeof args === 'number') {\n        args = { post: args }\n    }",
		"    if (Array.isArray(args)) {\n        args = {\n            post: args[0],\n        }\n    }",
		"    args = applyUrlDefaults(args)",
		"            .replace('{post}', parsedArgs.post.toString())\n            .replace(/\\/+$/, '') + queryParams(options)",
		"show.get = (",
		"show.head = (",
		"const posts = {\n    show: Object.assign(show, show),\n}\n\nexport default posts\n",
	)
	assertNotContains(t, file(t, out, "routes/posts/index.ts"), "validateParameters", "RouteFormDefinition", ".form")
}

func TestABoundFieldMayBePassedByItself(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "blog.show", URI: "/blog/{post:slug}", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers/blog.Show"},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/blog/index.ts"),
		"(args: { post: string | number | { slug: string | number } } | [post: string | number | { slug: string | number }] | string | number | { slug: string | number }, options?: RouteQueryOptions)",
		"url: '/blog/{post}',",
		"    if (typeof args === 'object' && !Array.isArray(args) && 'slug' in args) {\n        args = { post: args.slug }\n    }",
		"        post: typeof args.post === 'object'\n            ? args.post.slug\n            : args.post,",
	)
}

func TestOptionalParametersAreValidated(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "archive", URI: "/archive/{year?}/{month?}", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers.Archive"},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/index.ts"),
		"import { queryParams, type RouteQueryOptions, type RouteDefinition, applyUrlDefaults, validateParameters } from '../wayfinder'",
		"export const archive = (args?: { year?: string | number, month?: string | number } | [year: string | number, month: string | number], options?: RouteQueryOptions)",
		"    validateParameters(args, [\n        \"year\",\n        \"month\",\n    ])",
		"        year: args?.year,\n        month: args?.month,",
		".replace('{year?}', parsedArgs.year?.toString() ?? '')",
	)
	// Top-level names have no object to export.
	assertNotContains(t, file(t, out, "routes/index.ts"), "export default")
}

func TestDomainParametersComeFirst(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "dashboard", URI: "/dashboard/{tab}", Domain: "{account}.example.com", Methods: []string{"GET"}, Handler: "app/handlers.Dashboard"},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/index.ts"),
		"(args: { account: string | number, tab: string | number } | [account: string | number, tab: string | number], options?: RouteQueryOptions)",
		"url: '//{account}.example.com/dashboard/{tab}',",
		"methods: [\"get\"],",
	)
}

func TestTheApplicationsPathStartsEveryURL(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "home", URI: "/", Methods: []string{"GET"}},
		{Name: "posts.index", URI: "/posts", Methods: []string{"GET"}},
	}, wayfinder.Options{URL: "https://example.com/app/"})

	assertContains(t, file(t, out, "routes/index.ts"), "url: '/app',")
	assertContains(t, file(t, out, "routes/posts/index.ts"), "url: '/app/posts',")
}

func TestAWildcardIsFilledWhole(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "files", URI: "/files/{path...}", Methods: []string{"GET"}},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/index.ts"),
		"url: '/files/{path...}',",
		".replace('{path...}', parsedArgs.path.toString())",
	)
}

func TestARouteForEveryMethodHasAFunctionForEach(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "webhook", URI: "/webhook", Handler: "app/handlers.Webhook"},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/index.ts"),
		`methods: ["get","head","post","put","patch","delete","options"],`,
		"webhook.options = (",
	)
}

func TestUnknownMethodsAreLeftOut(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "dav", URI: "/dav", Methods: []string{"PROPFIND", "GET"}},
		{Name: "only", URI: "/only", Methods: []string{"PROPFIND"}},
	}, wayfinder.Options{})

	contents := file(t, out, "routes/index.ts")
	assertContains(t, contents, `methods: ["get"],`)
	assertNotContains(t, contents, "propfind", "export const only")
}

func TestFormsSpoofTheMethodsAFormCantSend(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "posts.update", URI: "/posts/{post}", Methods: []string{"PUT", "PATCH"}},
		{Name: "posts.store", URI: "/posts", Methods: []string{"POST"}},
		{Name: "search", URI: "/search", Methods: []string{"QUERY"}},
	}, wayfinder.Options{WithForm: true})

	posts := file(t, out, "routes/posts/index.ts")
	assertContains(t, posts,
		"type RouteFormDefinition",
		"const updateForm = (args: { post: string | number } | [post: string | number] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({\n    action: update.url(args, {\n        [options?.mergeQuery ? 'mergeQuery' : 'query']: {\n            _method: 'PUT',\n            ...(options?.query ?? options?.mergeQuery ?? {}),\n        }\n    }),\n    method: 'post',\n})",
		"updateForm.patch = (",
		"_method: 'PATCH',",
		"update.form = updateForm",
		"const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({\n    action: store.url(options),\n    method: 'post',\n})",
	)
	assertContains(t, file(t, out, "routes/index.ts"), "_method: 'QUERY',", "RouteDefinition<'query'>")
}

func TestReservedWordsAreRenamed(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "things.delete", URI: "/things/{export}", Methods: []string{"DELETE"}, Handler: "app/handlers/things.Delete"},
		{Name: "things.args", URI: "/things/{thing}/args", Methods: []string{"GET"}, Handler: "app/handlers/things.Args"},
	}, wayfinder.Options{})

	actions := file(t, out, "actions/app/handlers/things/index.ts")
	assertContains(t, actions,
		"export const deleteMethod = (args: { export: string | number } | [exportParam: string | number] | string | number",
		"    delete: Object.assign(deleteMethod, deleteMethod),",
		// A function named args names its arguments routeArgs.
		"export const args = (routeArgs: { thing: string | number }",
		"url: args.url(routeArgs, options),",
	)
	assertContains(t, file(t, out, "routes/things/index.ts"), "export const deleteMethod = (")
}

func TestHandlersAreGroupedByPackageAndType(t *testing.T) {
	out := generated(t, []web.Route{
		{URI: "/", Methods: []string{"GET"}, Handler: "app/handlers.Home"},
		{URI: "/posts", Methods: []string{"GET"}, Handler: "app/handlers/posts.Index"},
		{URI: "/cart", Methods: []string{"POST"}, Handler: "app/handlers.(*Cart).AddItem"},
		{URI: "/pdf", Methods: []string{"GET"}, Handler: "app/handlers.ShowPDF"},
	}, wayfinder.Options{})

	handlers := file(t, out, "actions/app/handlers/index.ts")
	assertContains(t, handlers,
		"import posts from './posts'",
		"import Cart from './Cart'",
		"export const home = (",
		"export const showPDF = (",
		"const handlers = {\n    home: Object.assign(home, home),\n    posts: Object.assign(posts, posts),\n    Cart: Object.assign(Cart, Cart),\n    showPDF: Object.assign(showPDF, showPDF),\n}\n\nexport default handlers\n",
	)
	assertContains(t, file(t, out, "actions/app/handlers/Cart/index.ts"), "export const addItem = (", "const Cart = {\n    addItem: Object.assign(addItem, addItem),\n}")
	assertContains(t, file(t, out, "actions/app/index.ts"), "import handlers from './handlers'", "const app = {\n    handlers: Object.assign(handlers, handlers),\n}")
	if _, ok := out.Files["actions/index.ts"]; ok {
		t.Error("the actions directory has a root index.ts")
	}
}

func TestOnlyNamedHandlersHaveActions(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "closure", URI: "/closure", Methods: []string{"GET"}, Handler: "app/routes.Web.func1"},
		{Name: "about", URI: "/about", Methods: []string{"GET"}, Handler: "inertia About"},
		{Name: "old", URI: "/old", Handler: "redirect to /new"},
		{Name: "metrics", URI: "/metrics", Methods: []string{"GET"}, Handler: "app.Metrics", Standard: true},
		{Name: "storage.local", URI: "/storage/{fallback...}", Handler: "go.laravel.com.mountedDisk.serve"},
	}, wayfinder.Options{})

	for path := range out.Files {
		if strings.HasPrefix(path, "actions/") {
			t.Errorf("%s was generated", path)
		}
	}
	routes := file(t, out, "routes/index.ts")
	assertContains(t, routes, "export const closure = (", " * @see app/routes.Web.func1", "export const about = (", " * @see inertia About", "export const old = (", "export const metrics = (")
	assertContains(t, file(t, out, "routes/storage/index.ts"), "export const local = (", "url: '/storage/{fallback...}',")
}

func TestRoutesThatShareAHandlerAreADictionary(t *testing.T) {
	out := generated(t, []web.Route{
		{URI: "/clients/{client}/payments", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers/payments.Index"},
		{URI: "/clients/{client}/payments-archive", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers/payments.Index"},
		{URI: "/exports/{report}", Methods: []string{"GET", "HEAD"}, Handler: "app/handlers/payments.Export"},
		{URI: "/exports/{report}", Methods: []string{"POST"}, Handler: "app/handlers/payments.Export"},
		{URI: "/exports/{report}", Methods: []string{"PUT", "PATCH"}, Handler: "app/handlers/payments.Export"},
	}, wayfinder.Options{})

	actions := file(t, out, "actions/app/handlers/payments/index.ts")
	assertContains(t, actions,
		" * Multiple routes resolve to app/handlers/payments.Index, so this export is a",
		"export const index = {\n    '/clients/{client}/payments': index",
		"    '/clients/{client}/payments-archive': index",
		"    'get /exports/{report}': exportMethod",
		"    'post /exports/{report}': exportMethod",
		"    'put|patch /exports/{report}': exportMethod",
		"    export: Object.assign(exportMethod, exportMethod),",
	)
	// The functions in the dictionary aren't exported themselves.
	if strings.Count(actions, "export const") != 2 {
		t.Errorf("want two exports, the dictionaries, in:\n%s", actions)
	}
}

func TestANameThatIsAlsoAPrefixMergesBoth(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "photos.index", URI: "/photos", Methods: []string{"GET"}},
		{Name: "photos.index.featured", URI: "/photos/featured", Methods: []string{"GET"}},
		{Name: "photos.photos.show", URI: "/photos/photos/{photo}", Methods: []string{"GET"}},
	}, wayfinder.Options{})

	photos := file(t, out, "routes/photos/index.ts")
	assertContains(t, photos,
		// "./index" would be this file, so the child is imported by its path.
		"from './index/index'",
		"export const index = (",
		"    index: Object.assign(index, index",
		"import photos from './photos'",
		// The child photos takes the name the object would have.
		"const photosNamespace = {\n",
		"    photos: Object.assign(photos, photos),",
		"export default photosNamespace\n",
	)
	assertContains(t, file(t, out, "routes/photos/index/index.ts"), "export const featured = (")
}

func TestDashedSegmentsAreCamelCasedKeys(t *testing.T) {
	out := generated(t, []web.Route{
		{Name: "two-factor.login", URI: "/two-factor-challenge", Methods: []string{"GET"}, Handler: "app/handlers/two-factor.Challenge"},
		{Name: "my-package::settings.edit", URI: "/settings", Methods: []string{"GET"}},
	}, wayfinder.Options{})

	assertContains(t, file(t, out, "routes/two-factor/index.ts"), "const twoFactor = {\n    login: Object.assign(login, login),\n}")
	assertContains(t, file(t, out, "actions/app/handlers/index.ts"), "import twoFactor from './two-factor'", "    twoFactor: Object.assign(twoFactor, twoFactor),")
	assertContains(t, file(t, out, "routes/namespaced/index.ts"), "import myPackage from './my-package'", "    myPackage: Object.assign(myPackage, myPackage),")
	assertContains(t, file(t, out, "routes/namespaced/my-package/settings/index.ts"), "export const edit = (")
}

func TestSkippedDirectoriesAreNeitherGeneratedNorPruned(t *testing.T) {
	routes := []web.Route{{Name: "home", URI: "/", Methods: []string{"GET"}, Handler: "app/handlers.Home"}}

	out := generated(t, routes, wayfinder.Options{SkipActions: true})
	if len(out.Dirs) != 1 || out.Dirs[0] != wayfinder.RoutesDir {
		t.Errorf("Dirs = %v, want routes", out.Dirs)
	}
	for path := range out.Files {
		if strings.HasPrefix(path, "actions/") {
			t.Errorf("%s was generated", path)
		}
	}

	out = generated(t, routes, wayfinder.Options{SkipRoutes: true})
	if len(out.Dirs) != 1 || out.Dirs[0] != wayfinder.ActionsDir {
		t.Errorf("Dirs = %v, want actions", out.Dirs)
	}
	if _, ok := out.Files["routes/index.ts"]; ok {
		t.Error("routes/index.ts was generated")
	}
}

func TestDocblocksNameWhereHandlersAreDeclared(t *testing.T) {
	out := generated(t, []web.Route{
		{URI: "/", Methods: []string{"GET"}, Handler: "github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers.Home"},
		{URI: "/comments", Methods: []string{"POST"}, Handler: "github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/comments.Controller[...].Store"},
		{URI: "/elsewhere", Methods: []string{"GET"}, Handler: "example.com/other.Show"},
	}, wayfinder.Options{Source: "internal/testapp"})

	assertContains(t, file(t, out, actions+"/index.ts"), " * @see internal/testapp/handlers/handlers.go:8\n")
	assertContains(t, file(t, out, actions+"/comments/Controller/index.ts"), " * @see internal/testapp/handlers/comments/comments.go:13\n")
	assertNotContains(t, file(t, out, "actions/example.com/other/index.ts"), ".go:")
}

func TestWriteChangesOnlyWhatChanged(t *testing.T) {
	dir := t.TempDir()
	routes := []web.Route{
		{Name: "home", URI: "/", Methods: []string{"GET"}, Handler: "app/handlers.Home"},
		{Name: "posts.index", URI: "/posts", Methods: []string{"GET"}, Handler: "app/handlers/posts.Index"},
	}
	if err := generated(t, routes, wayfinder.Options{}).Write(dir); err != nil {
		t.Fatal(err)
	}
	assertExists(t, dir, "wayfinder/index.ts", "routes/index.ts", "routes/posts/index.ts", "actions/app/handlers/index.ts", "actions/app/handlers/posts/index.ts")

	unchanged := filepath.Join(dir, "routes", "index.ts")
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(unchanged, past, past); err != nil {
		t.Fatal(err)
	}
	// A file of the user's beside the generated directories stays.
	mine := filepath.Join(dir, "app.ts")
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := generated(t, routes[:1], wayfinder.Options{}).Write(dir); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, dir, "routes/posts/index.ts", "routes/posts", "actions/app/handlers/posts")
	assertExists(t, dir, "app.ts", "routes/index.ts", "actions/app/handlers/index.ts")

	info, err := os.Stat(unchanged)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(past) {
		t.Error("an unchanged file was written")
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "routes"))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			t.Errorf("a temporary file was left: %s", entry.Name())
		}
	}
}

func TestWriteLeavesASkippedDirectoryAlone(t *testing.T) {
	dir := t.TempDir()
	routes := []web.Route{{Name: "home", URI: "/", Methods: []string{"GET"}, Handler: "app/handlers.Home"}}
	if err := generated(t, routes, wayfinder.Options{}).Write(dir); err != nil {
		t.Fatal(err)
	}

	if err := generated(t, nil, wayfinder.Options{SkipActions: true}).Write(dir); err != nil {
		t.Fatal(err)
	}
	assertExists(t, dir, "actions/app/handlers/index.ts")
	assertMissing(t, dir, "routes")
}

func TestABadURLIsAnError(t *testing.T) {
	if _, err := wayfinder.Generate(nil, wayfinder.Options{URL: "http://[::1"}); err == nil {
		t.Error("want an error for a URL that doesn't parse")
	}
}
