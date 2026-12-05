# laravel-go-wayfinder

Fully typed TypeScript functions for the routes and handlers of [Laravel for Go](https://go.laravel.com) applications. Your frontend calls its backend's endpoints like any other function, with no hardcoded URLs, guessed parameters, or routes kept in sync by hand.

It is a port of [`laravel/wayfinder`](https://github.com/laravel/wayfinder), written the Go way. It writes the same files, in the same shapes, with the same runtime, so Inertia's forms and links, `@laravel/vite-plugin-wayfinder` and the code you'd write against a Laravel application all work. See [Compared with laravel/wayfinder](#compared-with-laravelwayfinder).

- A function for every handler, grouped by package and type, and for every named route, grouped by name.
- `.url()`, a function per HTTP method (`.get()`, `.head()`, `.post()`, … `.query()`) and `.definition`.
- Parameters as a value, an object or a tuple, with `{post:slug}` fields, optional parameters, wildcards and domain parameters.
- Query strings with `query` and `mergeQuery`, and URL defaults.
- Form variants for conventional `<form>` submissions, with method spoofing.
- A `wayfinder:generate` command with Wayfinder's options, for the Vite plugin.

## Install

```sh
go get github.com/reusserdesign/laravel-go-wayfinder
```

It needs `go.laravel.com` v0.2.0 and Go 1.27, and nothing else.

## Set up

List the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	laravel "go.laravel.com"

	wayfinder "github.com/reusserdesign/laravel-go-wayfinder"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{wayfinder.New()},
		// ...
	}
}
```

Then generate the TypeScript:

```sh
laravel wayfinder:generate
```

It reads every route the application registers (web, API, bare and the routes of packages) and writes three directories to `resources/js`:

- `wayfinder/index.ts`, the runtime every generated file imports.
- `actions/`, a function for each handler, by package.
- `routes/`, a function for each named route, by name.

They are regenerated whole every time, so you can `.gitignore` them.

### The Vite plugin

[`@laravel/vite-plugin-wayfinder`](https://github.com/laravel/vite-plugin-wayfinder) runs the command when Vite builds and when your Go files change. Point it at the Laravel CLI and your Go files:

```sh
npm i -D @laravel/vite-plugin-wayfinder
```

```ts
import { wayfinder } from "@laravel/vite-plugin-wayfinder";

export default defineConfig({
    plugins: [
        wayfinder({
            command: "laravel wayfinder:generate",
            patterns: ["routes/**/*.go", "handlers/**/*.go", "bootstrap/**/*.go"],
        }),
        // ...
    ],
});
```

The plugin's `actions`, `routes`, `formVariants` and `path` options pass the command's options. The Laravel CLI builds the application before it runs the command, so the files are regenerated a few seconds after you save a route.

Exclude the generated directories from your formatter and linter, as `resources/js/actions`, `resources/js/routes` and `resources/js/wayfinder` in `.prettierignore` or oxfmt's `ignorePatterns`. In a deploy that builds the frontend without the Laravel CLI, run your built binary instead, as `command: "./app wayfinder:generate"`.

## Options

| Option | `Config` field | Does |
| --- | --- | --- |
| `--path=resources/ts` | `Path` | Writes the directories somewhere else, relative to `APP_BASE_PATH` unless absolute. |
| `--skip-actions` | `SkipActions` | Leaves out `actions/`. |
| `--skip-routes` | `SkipRoutes` | Leaves out `routes/`. |
| `--with-form` | `WithForm` | Adds form variants. |
| `--skip-database` | | Accepted for the Vite plugin. It changes nothing. |

`Config` sets the defaults, and the command's options override them, as `--with-form=false` does:

```go
wayfinder.New(wayfinder.Config{WithForm: true})
```

## Usage

Each function returns the URL and the route's first method:

```ts
import { show } from "@/actions/app/handlers/posts";

show(1); // { url: "/posts/1", method: "get" }
```

When you need only the URL, or another of the route's methods, call `.url()` or the method:

```ts
show.url(1); // "/posts/1"
show.head(1); // { url: "/posts/1", method: "head" }
show.definition; // { methods: ["get", "head"], url: "/posts/{post}" }
```

A route registered with the `QUERY` method, as `route.Match([]string{"QUERY"}, "/search", search.Show)`, gets a `query` function like any other method.

### Parameters

Parameters may be a value, an object or a tuple:

```ts
import { show } from "@/actions/app/handlers/posts";
import comments from "@/routes/posts/comments";

// One parameter...
show(1);
show({ post: 1 });

// Several, in the order of the route's path, as /posts/{post}/comments/{comment}...
comments.show([1, 2]);
comments.show({ post: 1, comment: 2 });
```

A route that binds by a field, as `/blog/{post:slug}`, also takes the field by itself, or an object with it:

```ts
show("hello-world");
show({ slug: "hello-world" });
show({ post: { slug: "hello-world" } });
```

Optional parameters, as `/archive/{year?}/{month?}`, may be left out from the end. Leaving out one before a given one throws. A wildcard, as `/files/{path...}`, takes the rest of the path, slashes and all. Domain parameters, as `{account}.example.com`, come before the path's.

A parameter's type is `string | number`, as handlers read every parameter as a string.

### Handlers

The `actions` directory follows your packages. A handler that is a function is in its package's directory, and one that is a method is in its type's directory below that. Names are camel-cased, so `ShowPDF` is `showPDF` and `HTMLExport` is `htmlExport`:

| Handler | Import |
| --- | --- |
| `app/handlers/posts.Show` | `import { show } from "@/actions/app/handlers/posts"` |
| `app/handlers.Home` | `import { home } from "@/actions/app/handlers"` |
| `app/handlers/billing.(*Billing).Invoices` | `import { invoices } from "@/actions/app/handlers/billing/Billing"` |

Each directory's default export holds its functions and the directories below it, so you may import a whole package:

```ts
import posts from "@/actions/app/handlers/posts";

posts.show(1);
```

Importing a whole package keeps its functions from being tree-shaken out of your bundle.

A handler named after a JavaScript reserved word, as `Delete`, is exported as `deleteMethod`, and is `delete` in the default export.

Only named functions and methods have actions. Function literals, view and Inertia routes, redirects and standard `http.Handler`s don't, and neither do the framework's own handlers. A method value of a generic type taken inside one of that type's methods, as [laravel-go-fortify](https://github.com/reusserdesign/laravel-go-fortify)'s handlers are, is a function literal to Go. Reach any of these routes by name.

### Named routes

Only routes with a name are in `routes/`. Name a route with `.Name("profile.update")` to get `update` from `@/routes/profile`.

```ts
import { show } from "@/routes/posts";

// Named posts.show...
show(1); // { url: "/posts/1", method: "get" }
```

A name with dashes is camel-cased in the default export, so `two-factor.login` is `twoFactor.login` from `@/routes`, and `login` from `@/routes/two-factor`.

### Several routes to one handler

When several routes reach one handler, the handler's export is a dictionary of them, keyed by URI:

```go
route.Get("/clients/{client}/payments", payments.Index).Name("clients.payments.index")
route.Get("/clients/{client}/payments-archive", payments.Index).Name("clients.payments.archive")
```

```ts
import { index } from "@/actions/app/handlers/payments";

index["/clients/{client}/payments"]({ client: 1 });
```

Routes that share a URI are keyed by their methods too, as `export["get /exports/{report}"]` and `export["put|patch /exports/{report}"]`. Importing the routes by name is often simpler:

```ts
import { index } from "@/routes/clients/payments";

index({ client: 1 }); // { url: "/clients/1/payments", method: "get" }
```

### Query strings

Every function takes `options` last. `query` adds a query string:

```ts
show(1, { query: { page: 1, sort_by: "name" } }); // { url: "/posts/1?page=1&sort_by=name", method: "get" }
```

`mergeQuery` merges with the page's current query string, where `null` or `undefined` removes a parameter:

```ts
// window.location.search = "?page=1&sort_by=category&q=shirt"

show.url(1, { mergeQuery: { page: 2, sort_by: null } }); // "/posts/1?page=2&q=shirt"
```

Arrays and objects become `tags[]=a` and `filter[status]=draft`, and booleans `1` and `0`.

### URL defaults

`setUrlDefaults` and `addUrlDefault` from the runtime fill a parameter that a call leaves out, such as the account of a multi-tenant application:

```ts
import { addUrlDefault } from "@/wayfinder";

addUrlDefault("account", "acme");
```

### Forms

With form variants on, `.form()` returns a `<form>`'s attributes. A form can only send `GET` and `POST`, so another method is spoofed with `_method`, which the framework reads:

```tsx
import { store, update } from "@/actions/app/handlers/posts";

<form {...store.form()}>{/* action="/posts" method="post" */}</form>
<form {...update.form(1)}>{/* action="/posts/1?_method=PUT" method="post" */}</form>
<form {...update.form.patch(1)}>{/* action="/posts/1?_method=PATCH" method="post" */}</form>
```

The framework's `SpoofMethods` middleware reads `_method` from the query string for `PUT`, `PATCH` and `DELETE`. It doesn't spoof `QUERY`, so the form variant of a `QUERY` route posts to it as `POST`.

### Inertia

Inertia takes Wayfinder's functions as they are:

```ts
import { useForm, Link } from "@inertiajs/react";
import { store, show } from "@/actions/app/handlers/posts";

const form = useForm({ title: "My post" });
form.submit(store()); // POST /posts

<Link href={show(1)}>My post</Link>;
```

## From Go

`wayfinder.Generate` returns the files for any routes, and `Output.Write` writes them, so a build tool or a test can generate them without the command:

```go
out, err := wayfinder.Generate(app.Routes(), wayfinder.Options{WithForm: true})
if err != nil {
	return err
}

return out.Write("resources/js")
```

`Write` leaves files whose contents haven't changed untouched, so a watcher sees only real changes, and deletes generated files that are no longer generated.

## Compared with laravel/wayfinder

The same:

- The runtime, `wayfinder/index.ts`, unchanged.
- The functions, their arguments and their `url`, method, `definition` and `form` variants.
- The `actions`, `routes` and `wayfinder` directories, barrel files, default exports, and the renaming of reserved words, dashed names and names that start with a digit.
- Dictionaries for several routes to one handler, keyed by URI and methods.
- `{param:field}` bindings, optional parameters, domains and the path of `APP_URL`.
- The command's name and options, unchanged files left alone, and stale files pruned.

Different:

- Actions follow Go packages and types, not PHP namespaces and controllers, and their functions are camel-cased Go names.
- Each directory is an `index.ts`, for actions as for routes. A package and the packages below it share a directory, and a handler named like a package below it is merged with it, as a route name that is also a prefix is.
- Parameters are typed `string | number`. Go handlers don't declare bound models, so there are no types from the database, and `--skip-database` changes nothing.
- Docblocks name the handler's function and, for the application's own packages, its file and line.
- The framework has no server-side URL defaults, so only the runtime's `setUrlDefaults` and `addUrlDefault` fill parameters.
- Wildcard parameters (`{path...}`) are supported.

## License

MIT. See [LICENSE](LICENSE). The runtime in `resources/wayfinder.ts` is laravel/wayfinder's, also MIT.
