// Package twofactor has a path with a dash.
package twofactor

import "go.laravel.com/web"

// Challenge answers the challenge.
func Challenge(r *web.Request) *web.Response { return web.Text("challenge") }
