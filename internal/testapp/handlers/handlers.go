// Package handlers holds handlers for Wayfinder's tests, laid out as an
// application's are.
package handlers

import "go.laravel.com/web"

// Home answers the home page.
func Home(r *web.Request) *web.Response { return web.Text("home") }

// Search answers a search, with any method a test registers.
func Search(r *web.Request) *web.Response { return web.Text("search") }

// Archive answers the archive, whose parameters are optional.
func Archive(r *web.Request) *web.Response { return web.Text("archive") }

// Files answers a file, whose path is a wildcard.
func Files(r *web.Request) *web.Response { return web.Text("files") }

// Same answers several routes.
func Same(r *web.Request) *web.Response { return web.Text("same") }

// Export answers two methods on one URI.
func Export(r *web.Request) *web.Response { return web.Text("export") }

// Delete is named after a JavaScript reserved word.
func Delete(r *web.Request) *web.Response { return web.Text("delete") }

// ShowPDF ends in an initialism.
func ShowPDF(r *web.Request) *web.Response { return web.Text("pdf") }

// Dashboard is served on an account's domain.
func Dashboard(r *web.Request) *web.Response { return web.Text("dashboard") }

// Posts is named like the posts package below this one.
func Posts(r *web.Request) *web.Response { return web.Text("posts") }
