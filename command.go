package wayfinder

import (
	"context"
	"errors"
	"flag"
	"path/filepath"

	"go.laravel.com/console"
)

// generateCommand is wayfinder:generate, which takes laravel/wayfinder's
// options, so @laravel/vite-plugin-wayfinder can run it.
type generateCommand struct {
	cfg Config
	app *application

	path                              string
	skipActions, skipRoutes, withForm bool
	skipDatabase                      bool
}

func (*generateCommand) Name() string { return "wayfinder:generate" }

func (*generateCommand) Description() string {
	return "Generate TypeScript definitions for routes and handlers"
}

func (g *generateCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&g.path, "path", g.cfg.Path, "Write the wayfinder, actions, and routes directories to this `directory` (default resources/js)")
	flags.BoolVar(&g.skipActions, "skip-actions", g.cfg.SkipActions, "Don't generate the actions of handlers")
	flags.BoolVar(&g.skipRoutes, "skip-routes", g.cfg.SkipRoutes, "Don't generate the named routes")
	flags.BoolVar(&g.withForm, "with-form", g.cfg.WithForm, "Generate a form variant of every function")
	// Wayfinder types route model bindings from the database, which Go
	// handlers don't declare, so this option, which the Vite plugin may
	// pass, changes nothing.
	flags.BoolVar(&g.skipDatabase, "skip-database", false, "Accepted for the Vite plugin; parameters are always typed as strings or numbers")
}

func (g *generateCommand) Run(_ context.Context, c *console.Console) error {
	routes, appURL, base, ok := g.app.routes()
	if !ok {
		return errors.New("wayfinder: the application's routes aren't registered: list wayfinder.New() in laravel.Options.Packages")
	}

	out, err := Generate(routes, Options{
		SkipActions: g.skipActions,
		SkipRoutes:  g.skipRoutes,
		WithForm:    g.withForm,
		URL:         appURL,
		Source:      base,
	})
	if err != nil {
		return err
	}

	dir := resolve(base, g.path)
	if err := out.Write(dir); err != nil {
		return err
	}

	shown := g.path
	if shown == "" {
		shown = DefaultPath
	}
	if !g.skipActions {
		c.Infof("[Wayfinder] Generated actions in %s", filepath.Join(shown, ActionsDir))
	}
	if !g.skipRoutes {
		c.Infof("[Wayfinder] Generated routes in %s", filepath.Join(shown, RoutesDir))
	}

	return nil
}
