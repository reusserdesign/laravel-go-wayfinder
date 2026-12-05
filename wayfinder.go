// Package wayfinder generates fully typed TypeScript functions for the routes
// and handlers of Laravel for Go applications, so a frontend calls its
// backend's endpoints like any other function, without hardcoded URLs.
//
// It is a port of laravel/wayfinder. Install the package in bootstrap/app.go:
//
//	Packages: []laravel.Package{wayfinder.New()},
//
// and generate the TypeScript with its command:
//
//	laravel wayfinder:generate
//
// which writes resources/js/wayfinder, resources/js/actions (a function for
// each handler, by package) and resources/js/routes (one for each named
// route, by name):
//
//	import { show } from "@/actions/app/handlers/posts";
//	import posts from "@/routes/posts";
//
//	show(1); // { url: "/posts/1", method: "get" }
//	posts.show.url({ post: 1 }); // "/posts/1"
//
// The generated files use the same runtime and the same shapes as
// laravel/wayfinder's, so Inertia's forms and links take them as they take
// a Laravel application's.
package wayfinder

import (
	"cmp"
	"path/filepath"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// DefaultPath is where Wayfinder writes its directories unless Config.Path
// or the command's --path says otherwise.
const DefaultPath = "resources/js"

// Config is Wayfinder's configuration. Its fields are the defaults of the
// wayfinder:generate command's options, which override them.
type Config struct {
	// Path is the directory the wayfinder, actions, and routes directories
	// are written to, relative to the application's base path. Empty means
	// resources/js.
	Path string
	// SkipActions stops Wayfinder from generating the actions directory, as
	// --skip-actions does.
	SkipActions bool
	// SkipRoutes stops Wayfinder from generating the routes directory, as
	// --skip-routes does.
	SkipRoutes bool
	// WithForm generates a form variant of every function, as --with-form
	// does.
	WithForm bool
}

// Wayfinder is the package. Install it with laravel.Options.Packages.
type Wayfinder struct {
	cfg Config
}

// New returns the package. Pass no Config for Wayfinder's defaults, or one
// Config.
func New(cfg ...Config) *Wayfinder {
	w := &Wayfinder{}
	if len(cfg) > 0 {
		w.cfg = cfg[0]
	}

	return w
}

// Register installs the package in an application: the wayfinder:generate
// command, which reads the application's routes.
func (w *Wayfinder) Register(app *laravel.Registrar) error {
	// Bare routes are registered on the application's root router, which
	// holds every route of the application once it has started, so the
	// command keeps it to read them when it runs.
	application := &application{}
	app.Bare(func(route *routing.Router, cfg *config.Config) {
		application.set(route, cfg)
	})
	app.Commands(&generateCommand{cfg: w.cfg, app: application})

	return nil
}

// application is what the command reads from the application it runs in.
type application struct {
	mu     sync.Mutex
	router *routing.Router
	cfg    *config.Config
}

func (a *application) set(router *routing.Router, cfg *config.Config) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.router, a.cfg = router, cfg
}

// routes returns the application's routes, its URL, and its base path. It
// returns false before the application has registered its routes.
func (a *application) routes() (routes []web.Route, appURL, base string, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.router == nil {
		return nil, "", "", false
	}

	return a.router.Routes(), a.cfg.App.URL, a.cfg.App.BasePath, true
}

// resolve returns path relative to the application's base path, unless it
// is absolute.
func resolve(base, path string) string {
	path = cmp.Or(path, DefaultPath)
	if filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(base, path)
}
