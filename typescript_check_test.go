package wayfinder_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	wayfinder "github.com/reusserdesign/laravel-go-wayfinder"
)

// TestTheGeneratedTypeScriptCompilesAndRuns type-checks the generated
// TypeScript with tsc --strict and runs testdata/typescript/check.ts, which
// calls it as a frontend does. It needs Node and the network, for npx, so it
// runs only with WAYFINDER_TYPESCRIPT=1.
func TestTheGeneratedTypeScriptCompilesAndRuns(t *testing.T) {
	if os.Getenv("WAYFINDER_TYPESCRIPT") != "1" {
		t.Skip("set WAYFINDER_TYPESCRIPT=1 to check the generated TypeScript with Node")
	}

	dir := t.TempDir()
	for _, name := range []string{"tsconfig.json", "check.ts"} {
		contents, err := os.ReadFile(filepath.Join("testdata", "typescript", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := newApp(t, wayfinder.New(), webRoutes)
	client.CommandArgs([]string{"wayfinder:generate", "--path=" + filepath.Join(dir, "generated"), "--with-form"}).AssertSuccessful()

	run := func(args ...string) {
		t.Helper()

		cmd := exec.CommandContext(t.Context(), "npx", append([]string{"--yes"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("npx %v: %v\n%s", args, err, out)
		}
	}
	run("--package", "typescript@5", "tsc", "-p", ".")
	run("tsx@4", "check.ts")
}
