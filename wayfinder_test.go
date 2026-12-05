package wayfinder_test

import (
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"

	wayfinder "github.com/reusserdesign/laravel-go-wayfinder"
	"github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers"
	"github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/posts"
)

func TestTheCommandGeneratesTheApplicationsRoutes(t *testing.T) {
	client := newApp(t, wayfinder.New(), webRoutes)

	dir := t.TempDir()
	client.CommandArgs([]string{"wayfinder:generate", "--path=" + dir}).
		AssertSuccessful().
		AssertErrorOutputContains("[Wayfinder] Generated actions in " + filepath.Join(dir, "actions")).
		AssertErrorOutputContains("[Wayfinder] Generated routes in " + filepath.Join(dir, "routes"))

	assertExists(t, dir,
		"wayfinder/index.ts",
		"routes/index.ts",
		"routes/posts/index.ts",
		"routes/blog/index.ts",
		"routes/exports/index.ts",
		"routes/accounts/index.ts",
		"routes/two-factor/index.ts",
		"routes/comments/index.ts",
		actions+"/index.ts",
		actions+"/posts/index.ts",
		actions+"/comments/Controller/index.ts",
		actions+"/two-factor/index.ts",
	)

	resource := read(t, dir, "routes/posts/index.ts")
	assertContains(t, resource,
		"export const index = (", "export const create = (", "export const store = (", "export const show = (",
		"export const edit = (", "export const update = (", "export const destroy = (",
		`methods: ["put","patch"],`,
		"url: '/posts/{post}/edit',",
	)

	// posts.Show answers /posts/{post} and /blog/{post:slug}.
	assertContains(t, read(t, dir, actions+"/posts/index.ts"),
		"export const show = {\n    '/posts/{post}': show",
		"    '/blog/{post}': show",
		" * @see github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/posts.Show\n * @see internal/testapp/handlers/posts/posts.go:",
	)

	handlerIndex := read(t, dir, actions+"/index.ts")
	assertContains(t, handlerIndex,
		"export const home = (",
		"export const deleteMethod = (",
		"export const showPDF = (",
		"RouteDefinition<'query'>",
		// Posts is merged with the posts package below it.
		"    posts: Object.assign(posts, posts",
	)

	assertContains(t, read(t, dir, actions+"/comments/Controller/index.ts"), "export const show = (", "export const store = (")
	assertContains(t, read(t, dir, "routes/index.ts"),
		"export const closure = (",
		"export const about = (",
		"export const metrics = (",
		"export const postsPage = (",
	)
	assertContains(t, read(t, dir, "routes/accounts/index.ts"), "url: '//{account}.example.com/dashboard/{tab}',")
}

func TestTheCommandTakesWayfindersOptions(t *testing.T) {
	client := newApp(t, wayfinder.New(), webRoutes)

	dir := generate(t, client, "--skip-actions", "--with-form", "--skip-database")
	assertMissing(t, dir, "actions")
	assertContains(t, read(t, dir, "routes/posts/index.ts"), "update.form = updateForm", "_method: 'PATCH'")

	dir = generate(t, client, "--skip-routes")
	assertMissing(t, dir, "routes")
	assertExists(t, dir, "wayfinder/index.ts", actions+"/index.ts")
	assertNotContains(t, read(t, dir, actions+"/index.ts"), ".form = ")
}

func TestTheConfigSetsTheCommandsDefaults(t *testing.T) {
	client := newApp(t, wayfinder.New(wayfinder.Config{WithForm: true, SkipActions: true}), webRoutes)

	dir := generate(t, client)
	assertMissing(t, dir, "actions")
	assertContains(t, read(t, dir, "routes/posts/index.ts"), "update.form = updateForm")

	dir = generate(t, client, "--with-form=false", "--skip-actions=false")
	assertExists(t, dir, actions+"/index.ts")
	assertNotContains(t, read(t, dir, "routes/posts/index.ts"), ".form = ")
}

func TestTheDefaultPathIsUnderTheBasePath(t *testing.T) {
	base := t.TempDir()
	client := newApp(t, wayfinder.New(), webRoutes, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	client.Command("wayfinder:generate").AssertSuccessful().AssertErrorOutputContains("[Wayfinder] Generated routes in resources/js/routes")
	assertExists(t, base, "resources/js/wayfinder/index.ts", "resources/js/routes/posts/index.ts")

	client.Command("wayfinder:generate --path=frontend").AssertSuccessful()
	assertExists(t, base, "frontend/routes/posts/index.ts")
}

func TestTheConfigsPathIsUnderTheBasePath(t *testing.T) {
	base := t.TempDir()
	client := newApp(t, wayfinder.New(wayfinder.Config{Path: "resources/ts"}), webRoutes, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	client.Command("wayfinder:generate").AssertSuccessful()
	assertExists(t, base, "resources/ts/routes/posts/index.ts")
}

func TestTheApplicationsURLPathStartsEveryRoute(t *testing.T) {
	client := newApp(t, wayfinder.New(), webRoutes, laraveltest.Env(map[string]string{"APP_URL": "https://example.com/shop"}))

	dir := generate(t, client)
	assertContains(t, read(t, dir, "routes/posts/index.ts"), "url: '/shop/posts/{post}',")
	assertContains(t, read(t, dir, "routes/accounts/index.ts"), "url: '//{account}.example.com/shop/dashboard/{tab}',")
}

func TestRunningAgainPrunesRoutesThatAreGone(t *testing.T) {
	dir := t.TempDir()

	first := newApp(t, wayfinder.New(), webRoutes)
	first.CommandArgs([]string{"wayfinder:generate", "--path=" + dir}).AssertSuccessful()
	assertExists(t, dir, "routes/posts/index.ts", actions+"/posts/index.ts")

	second := newApp(t, wayfinder.New(), func(route *routing.Router) {
		route.Get("/", handlers.Home).Name("home")
	})
	second.CommandArgs([]string{"wayfinder:generate", "--path=" + dir}).AssertSuccessful()
	assertMissing(t, dir, "routes/posts", actions+"/posts")
	assertExists(t, dir, "routes/index.ts", actions+"/index.ts")
}

func TestAPackagesAndTheAPIsRoutesAreIncluded(t *testing.T) {
	pkg := packageFunc(func(app *laravel.Registrar) error {
		app.Web(func(route *routing.Router, _ *config.Config) {
			route.Get("/package", handlers.Home).Name("package.home")
		})

		return nil
	})
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{wayfinder.New(), pkg},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/posts", posts.Index).Name("api.posts.index")
			},
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Post("/webhooks/stripe", posts.Store).Name("webhooks.stripe")
			},
		},
	})

	dir := generate(t, client)
	assertContains(t, read(t, dir, "routes/package/index.ts"), "url: '/package',")
	assertContains(t, read(t, dir, "routes/api/posts/index.ts"), "url: '/api/posts',")
	assertContains(t, read(t, dir, "routes/webhooks/index.ts"), "url: '/webhooks/stripe',")

	// The API's fallback is the framework's, and has no name.
	for _, file := range []string{"routes/index.ts", actions + "/posts/index.ts"} {
		if contents, err := os.ReadFile(filepath.Join(dir, file)); err == nil {
			assertNotContains(t, string(contents), "{fallback...}")
		}
	}
}

func TestTheCommandIsListed(t *testing.T) {
	client := newApp(t, wayfinder.New(), webRoutes)

	result := client.Command("list").AssertSuccessful()
	result.AssertOutputContains("wayfinder:generate")

	help := client.Command("help wayfinder:generate").AssertSuccessful().AssertOutputContains("Generate TypeScript definitions")
	for _, option := range []string{"--path", "--skip-actions", "--skip-routes", "--with-form", "--skip-database"} {
		help.AssertOutputContains(option)
	}
}

// packageFunc is a package made of its Register method.
type packageFunc func(app *laravel.Registrar) error

func (p packageFunc) Register(app *laravel.Registrar) error { return p(app) }
