// The generated TypeScript of helpers_test.go's webRoutes, with forms,
// called as a frontend calls it. TestTheGeneratedTypeScriptCompilesAndRuns
// type-checks it with tsc --strict, then runs it.
import { setUrlDefaults } from "./generated/wayfinder";
import { archive, files, home, search } from "./generated/routes";
import accounts from "./generated/routes/accounts";
import blog from "./generated/routes/blog";
import comments from "./generated/routes/comments";
import exportsRoutes from "./generated/routes/exports";
import posts, { show } from "./generated/routes/posts";
import twoFactor from "./generated/routes/two-factor";
import handlers, { deleteMethod, same } from "./generated/actions/github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers";
import * as postActions from "./generated/actions/github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/posts";
import Controller from "./generated/actions/github.com/reusserdesign/laravel-go-wayfinder/internal/testapp/handlers/comments/Controller";

let failures = 0;

const equal = (actual: unknown, expected: unknown) => {
    if (JSON.stringify(actual) !== JSON.stringify(expected)) {
        failures++;
        console.error(`want ${JSON.stringify(expected)}, got ${JSON.stringify(actual)}`);
    }
};

const throws = (fn: () => unknown) => {
    try {
        fn();
    } catch {
        return;
    }
    failures++;
    console.error(`want an error from ${fn}`);
};

// Functions return the URL and the first method.
equal(home(), { url: "/", method: "get" });
equal(show(1), { url: "/posts/1", method: "get" });
equal(show.head(1), { url: "/posts/1", method: "head" });
equal(posts.store(), { url: "/posts", method: "post" });
equal(posts.update(1), { url: "/posts/1", method: "put" });
equal(posts.update.patch(1), { url: "/posts/1", method: "patch" });
equal(posts.destroy(1), { url: "/posts/1", method: "delete" });
equal(show.definition, { methods: ["get", "head"], url: "/posts/{post}" });

// A parameter may be a value, an object, or a tuple.
equal(show.url(7), "/posts/7");
equal(show.url("7"), "/posts/7");
equal(show.url({ post: 7 }), "/posts/7");
equal(show.url([7]), "/posts/7");
equal(posts.edit.url(3), "/posts/3/edit");

// A bound field may be passed by itself, or in an object.
equal(blog.show.url("hello-world"), "/blog/hello-world");
equal(blog.show.url({ slug: "hello-world" }), "/blog/hello-world");
equal(blog.show.url({ post: "hello-world" }), "/blog/hello-world");
equal(blog.show.url({ post: { slug: "hello-world" } }), "/blog/hello-world");

// Optional parameters may be left out from the end only.
equal(archive.url(), "/archive");
equal(archive.url({ year: 2026 }), "/archive/2026");
equal(archive.url({ year: 2026, month: 12 }), "/archive/2026/12");
equal(archive.url({ year: 0, month: 0 }), "/archive/0/0");
equal(archive.url([2026, 1]), "/archive/2026/1");
throws(() => archive.url({ month: 12 }));

// A wildcard takes slashes.
equal(files.url("reports/2026/summary.pdf"), "/files/reports/2026/summary.pdf");

// Domain parameters come first.
equal(accounts.dashboard.url({ account: "acme", tab: "billing" }), "//acme.example.com/dashboard/billing");
equal(accounts.dashboard.url(["acme", "billing"]), "//acme.example.com/dashboard/billing");

// QUERY is a method like the others.
equal(search(), { url: "/search", method: "query" });
equal(search.query(), { url: "/search", method: "query" });

// Query strings.
equal(show.url(1, { query: { page: 2, sort: "name" } }), "/posts/1?page=2&sort=name");
equal(show.url(1, { query: { tags: ["a", "b"], on: true, off: false } }), "/posts/1?tags%5B%5D=a&tags%5B%5D=b&on=1&off=0");
equal(show.url(1, { query: { filter: { status: "draft" } } }), "/posts/1?filter%5Bstatus%5D=draft");
equal(show.url(1, { query: { gone: null } }), "/posts/1");

// URL defaults fill parameters the call leaves out.
setUrlDefaults({ account: "acme" });
equal(accounts.dashboard.url({ tab: "billing" } as { account: string; tab: string }), "//acme.example.com/dashboard/billing");
setUrlDefaults({});

// Forms can only GET or POST, so other methods are spoofed.
equal(posts.store.form(), { action: "/posts", method: "post" });
equal(posts.update.form(1), { action: "/posts/1?_method=PUT", method: "post" });
equal(posts.update.form.patch(1), { action: "/posts/1?_method=PATCH", method: "post" });
equal(posts.destroy.form(1), { action: "/posts/1?_method=DELETE", method: "post" });
equal(show.form(1), { action: "/posts/1", method: "get" });
equal(show.form.head(1, { query: { page: 2 } }), { action: "/posts/1?_method=HEAD&page=2", method: "get" });
equal(search.form(), { action: "/search?_method=QUERY", method: "post" });

// Actions are grouped by package, then by type.
equal(handlers.home(), { url: "/", method: "get" });
equal(deleteMethod(1), { url: "/things/1", method: "delete" });
equal(handlers.delete.url(1), "/things/1");
equal(handlers.showPDF.url(4), "/reports/4/pdf");
equal(postActions.index(), { url: "/posts", method: "get" });
equal(handlers.posts.index.url(), "/posts");
equal(Controller.show.url(9), "/comments/9");
equal(handlers.comments.Controller.store(), { url: "/comments", method: "post" });

// Posts is a handler, and the posts package below it.
equal(handlers.posts(), { url: "/posts-page", method: "get" });
equal(handlers.posts.store(), { url: "/posts", method: "post" });

// Routes that share a handler are a dictionary.
equal(same["/same-1"](), { url: "/same-1", method: "get" });
equal(same["/same-2"].url(), "/same-2");
equal(handlers.export["get /exports/{report}"](5), { url: "/exports/5", method: "get" });
equal(handlers.export["post /exports/{report}"](5), { url: "/exports/5", method: "post" });
equal(postActions.show["/blog/{post}"].url("hello"), "/blog/hello");
equal(exportsRoutes.run.url(5), "/exports/5");

// Named routes.
equal(twoFactor.login(), { url: "/two-factor-challenge", method: "get" });
equal(comments.show.url(2), "/comments/2");

if (failures > 0) {
    throw new Error(`${failures} failed`);
}
console.log("ok");
