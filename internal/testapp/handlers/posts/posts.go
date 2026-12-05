// Package posts holds a resource's handlers for Wayfinder's tests.
package posts

import "go.laravel.com/web"

func Index(r *web.Request) *web.Response   { return web.Text("index") }
func Create(r *web.Request) *web.Response  { return web.Text("create") }
func Store(r *web.Request) *web.Response   { return web.Text("store") }
func Show(r *web.Request) *web.Response    { return web.Text("show") }
func Edit(r *web.Request) *web.Response    { return web.Text("edit") }
func Update(r *web.Request) *web.Response  { return web.Text("update") }
func Destroy(r *web.Request) *web.Response { return web.Text("destroy") }
