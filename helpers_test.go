package wayfinder_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	wayfinder "github.com/reusserdesign/laravel-go-wayfinder"
	"github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers"
	"github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/comments"
	"github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/posts"
	twofactor "github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/two-factor"
)

// actions is where the test handlers' actions are generated.
const actions = "actions/github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers"

// newApp returns a test application with Wayfinder installed and routes
// registered.
func newApp(t testing.TB, w *wayfinder.Wayfinder, routes func(route *routing.Router), with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{w},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				routes(route)
			},
		},
	}, with...)
}

// webRoutes are routes like an application's, with every kind of parameter
// and handler.
func webRoutes(route *routing.Router) {
	route.Get("/", handlers.Home).Name("home")
	route.Resource("posts", routing.Resource{
		Index:   posts.Index,
		Create:  posts.Create,
		Store:   posts.Store,
		Show:    posts.Show,
		Edit:    posts.Edit,
		Update:  posts.Update,
		Destroy: posts.Destroy,
	})
	route.Get("/blog/{post:slug}", posts.Show).Name("blog.show")
	route.Get("/archive/{year?}/{month?}", handlers.Archive).Name("archive")
	route.Get("/files/{path...}", handlers.Files).Name("files")
	route.Get("/same-1", handlers.Same)
	route.Get("/same-2", handlers.Same)
	route.Get("/exports/{report}", handlers.Export).Name("exports.show")
	route.Post("/exports/{report}", handlers.Export).Name("exports.run")
	route.Delete("/things/{thing}", handlers.Delete).Name("things.delete")
	route.Get("/reports/{report}/pdf", handlers.ShowPDF).Name("reports.pdf")
	route.Match([]string{"QUERY"}, "/search", handlers.Search).Name("search")
	route.Get("/posts-page", handlers.Posts).Name("posts-page")
	route.Domain("{account}.example.com").Get("/dashboard/{tab}", handlers.Dashboard).Name("accounts.dashboard")
	route.Get("/two-factor-challenge", twofactor.Challenge).Name("two-factor.login")

	controller := &comments.Controller[int]{}
	route.Get("/comments/{comment}", controller.Show).Name("comments.show")
	route.Post("/comments", comments.Controller[int]{}.Store).Name("comments.store")
	route.Get("/comments", controller.List()).Name("comments.index")

	route.Get("/closure", func(r *web.Request) *web.Response { return web.Text("closure") }).Name("closure")
	route.Inertia("/about", "About").Name("about")
	route.Redirect("/old", "/new")
	route.Handle("GET /metrics", http.NotFoundHandler()).Name("metrics")
}

// generate runs wayfinder:generate with args into a new directory, and
// returns the directory.
func generate(t *testing.T, client *laraveltest.Client, args ...string) string {
	t.Helper()

	dir := t.TempDir()
	client.CommandArgs(append([]string{"wayfinder:generate", "--path=" + dir}, args...)).AssertSuccessful()

	return dir
}

// read returns a generated file.
func read(t *testing.T, dir, file string) string {
	t.Helper()

	contents, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file)))
	if err != nil {
		t.Fatalf("reading %s: %v", file, err)
	}

	return string(contents)
}

// assertContains fails unless s contains each of want.
func assertContains(t *testing.T, s string, want ...string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("missing %q in:\n%s", w, s)
		}
	}
}

// assertNotContains fails if s contains any of unwanted.
func assertNotContains(t *testing.T, s string, unwanted ...string) {
	t.Helper()

	for _, u := range unwanted {
		if strings.Contains(s, u) {
			t.Errorf("unexpected %q in:\n%s", u, s)
		}
	}
}

// assertExists fails unless each file exists under dir.
func assertExists(t *testing.T, dir string, files ...string) {
	t.Helper()

	for _, file := range files {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file))); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

// assertMissing fails if any file exists under dir.
func assertMissing(t *testing.T, dir string, files ...string) {
	t.Helper()

	for _, file := range files {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file))); err == nil {
			t.Errorf("%s exists, but shouldn't", file)
		}
	}
}
