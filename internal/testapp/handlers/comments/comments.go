// Package comments holds handlers that are methods, as a package's are.
package comments

import "go.laravel.com/web"

// Controller holds the comment handlers.
type Controller[T any] struct{}

// Show shows a comment.
func (c *Controller[T]) Show(r *web.Request) *web.Response { return web.Text("comment") }

// Store stores a comment.
func (c Controller[T]) Store(r *web.Request) *web.Response { return web.Text("stored") }

// list is unexported.
func (c *Controller[T]) list(r *web.Request) *web.Response { return web.Text("list") }

// List returns the unexported handler as a method value.
func (c *Controller[T]) List() web.Handler { return c.list }
