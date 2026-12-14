package laravelhtmldiff_test

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-htmldiff"
	"github.com/bowerbird-si/laravel-go-htmldiff/laravelhtmldiff"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const replacement = `<p><del class="diffmod">Draft</del><ins class="diffmod">Approved</ins></p>`

func startApp(t *testing.T, options laravel.Options) *laravel.App {
	t.Helper()
	if options.Env == nil {
		options.Env = config.NewEnv(nil)
	}
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestDefaultRegistration(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		pkg  *laravelhtmldiff.Package
	}{
		{"constructor", laravelhtmldiff.New()},
		{"zero value", &laravelhtmldiff.Package{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app := startApp(t, laravel.Options{
				Packages: []laravel.Package{tc.pkg},
				Routes: laravel.Routes{
					API: func(route *routing.Router, _ *config.Config) {
						route.Get("/diff", func(r *web.Request) *web.Response {
							html, err := laravelhtmldiff.Diff(r.Context(), "<p>Draft</p>", "<p>Approved</p>")
							if err != nil {
								return web.Fail(err)
							}
							return web.Text(html)
						})
					},
				},
			})
			ctx := app.Context(t.Context())
			want := laravelhtmldiff.Config{
				RepeatingWordsAccuracy:      1,
				IgnoreWhitespaceDifferences: true,
				Limits:                      htmldiff.DefaultLimits(),
			}
			if got := laravelhtmldiff.ConfigFrom(ctx); !reflect.DeepEqual(got, want) {
				t.Fatalf("config = %+v, want %+v", got, want)
			}
			if first, second := laravelhtmldiff.From(ctx), laravelhtmldiff.From(app.Context(t.Context())); first == nil || first != second {
				t.Fatal("expected a shared differ per application")
			}
			recorder := httptest.NewRecorder()
			app.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://localhost/api/diff", nil))
			if got := recorder.Body.String(); recorder.Code != http.StatusOK || got != replacement {
				t.Fatalf("GET /api/diff = (%d, %q), want (200, %q)", recorder.Code, got, replacement)
			}
		})
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Parallel()
	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{laravelhtmldiff.New()},
		Env: config.NewEnv(map[string]string{
			"HTMLDIFF_REPEATING_WORDS_ACCURACY":      ` "0.75" `,
			"HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES": "off",
			"HTMLDIFF_ORPHAN_MATCH_THRESHOLD":        "0.25",
			"HTMLDIFF_MAX_INPUT_BYTES":               "0",
			"HTMLDIFF_MAX_TOKENS":                    "12",
			"HTMLDIFF_MAX_BLOCK_EXPRESSIONS":         "3",
			"HTMLDIFF_MAX_BLOCK_EXPRESSION_BYTES":    "14",
			"HTMLDIFF_MAX_BLOCK_MATCHES":             "17",
			"HTMLDIFF_MAX_REGEX_NODES":               "15",
			"HTMLDIFF_MAX_MATCH_COMPARISONS":         "16",
			"HTMLDIFF_MAX_MATCH_WINDOWS":             "18",
			"HTMLDIFF_MAX_MATCH_KEY_BYTES":           "19",
		}),
	})
	ctx := app.Context(t.Context())
	want := laravelhtmldiff.Config{
		RepeatingWordsAccuracy: 0.75,
		OrphanMatchThreshold:   0.25,
		Limits: htmldiff.Limits{
			MaxTokens:               12,
			MaxBlockExpressions:     3,
			MaxBlockExpressionBytes: 14,
			MaxBlockMatches:         17,
			MaxRegexNodes:           15,
			MaxMatchComparisons:     16,
			MaxMatchWindows:         18,
			MaxMatchKeyBytes:        19,
		},
	}
	if got := laravelhtmldiff.ConfigFrom(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("config = %+v, want %+v", got, want)
	}
	if _, err := laravelhtmldiff.Diff(ctx, "", "x"); !errors.Is(err, htmldiff.ErrInputTooLarge) {
		t.Fatalf("diff returned %v, want ErrInputTooLarge for the explicit zero limit", err)
	}
}

func TestCallbacksAndConfigIsolation(t *testing.T) {
	t.Parallel()
	patterns := []string{`/\d+ Jan/`}
	callbacks := []func(*laravelhtmldiff.Config){
		func(cfg *laravelhtmldiff.Config) {
			if cfg.RepeatingWordsAccuracy != 0.5 {
				t.Errorf("callback should see the environment override, got %v", cfg.RepeatingWordsAccuracy)
			}
			cfg.RepeatingWordsAccuracy = 0.75
			cfg.BlockExpressions = patterns
		},
		nil,
		func(cfg *laravelhtmldiff.Config) {
			if cfg.RepeatingWordsAccuracy != 0.75 {
				t.Errorf("callback should see the preceding callback's change, got %v", cfg.RepeatingWordsAccuracy)
			}
			cfg.RepeatingWordsAccuracy = 1
		},
	}
	pkg := laravelhtmldiff.New(callbacks...)
	callbacks[0] = nil
	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Env:      config.NewEnv(map[string]string{"HTMLDIFF_REPEATING_WORDS_ACCURACY": "0.5"}),
	})
	ctx := app.Context(t.Context())

	patterns[0] = "["
	cfg := laravelhtmldiff.ConfigFrom(ctx)
	if cfg.RepeatingWordsAccuracy != 1 || !reflect.DeepEqual(cfg.BlockExpressions, []string{`/\d+ Jan/`}) {
		t.Fatalf("registered config = %+v", cfg)
	}
	cfg.RepeatingWordsAccuracy = 0
	cfg.BlockExpressions[0] = "["
	clone := laravelhtmldiff.From(ctx).Config()
	if clone.RepeatingWordsAccuracy != 1 || !reflect.DeepEqual(clone.BlockExpressions, []string{`/\d+ Jan/`}) {
		t.Fatalf("mutating ConfigFrom changed registered config: %+v", clone)
	}
	checkDateDiff(t, laravelhtmldiff.From(ctx).Diff)
}

func TestMalformedEnvironmentFailsStartup(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ key, value string }{
		{"HTMLDIFF_REPEATING_WORDS_ACCURACY", "1.01"},
		{"HTMLDIFF_REPEATING_WORDS_ACCURACY", "NaN"},
		{"HTMLDIFF_REPEATING_WORDS_ACCURACY", "0.75oops"},
		{"HTMLDIFF_ORPHAN_MATCH_THRESHOLD", "-0.1"},
		{"HTMLDIFF_ORPHAN_MATCH_THRESHOLD", "Inf"},
		{"HTMLDIFF_ORPHAN_MATCH_THRESHOLD", "-Inf"},
		{"HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES", "maybe"},
		{"HTMLDIFF_MAX_INPUT_BYTES", "-1"},
		{"HTMLDIFF_MAX_TOKENS", "1.5"},
		{"HTMLDIFF_MAX_BLOCK_EXPRESSIONS", "999999999999999999999"},
		{"HTMLDIFF_MAX_BLOCK_EXPRESSION_BYTES", "not-a-number"},
		{"HTMLDIFF_MAX_BLOCK_MATCHES", "-2"},
		{"HTMLDIFF_MAX_REGEX_NODES", "abc"},
		{"HTMLDIFF_MAX_MATCH_COMPARISONS", "-3"},
		{"HTMLDIFF_MAX_MATCH_WINDOWS", "-4"},
		{"HTMLDIFF_MAX_MATCH_KEY_BYTES", "-5"},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			t.Parallel()
			pkg := laravelhtmldiff.New(func(*laravelhtmldiff.Config) {
				t.Error("startup must reject the environment before running callbacks")
			})
			app, err := laravel.New(laravel.Options{
				Packages: []laravel.Package{pkg},
				Env:      config.NewEnv(map[string]string{tc.key: tc.value}),
			})
			if app != nil || err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("startup error = %v, want failure identifying %s", err, tc.key)
			}
		})
	}
}

func TestInvalidConfigFailsStartup(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		configure func(*laravelhtmldiff.Config)
		err       error
	}{
		{"NaN", func(c *laravelhtmldiff.Config) { c.RepeatingWordsAccuracy = math.NaN() }, htmldiff.ErrInvalidOption},
		{"infinite", func(c *laravelhtmldiff.Config) { c.OrphanMatchThreshold = math.Inf(1) }, htmldiff.ErrInvalidOption},
		{"negative limit", func(c *laravelhtmldiff.Config) { c.Limits.MaxTokens = -1 }, htmldiff.ErrInvalidOption},
		{"syntax", func(c *laravelhtmldiff.Config) { c.BlockExpressions = []string{"["} }, htmldiff.ErrInvalidBlockExpression},
		{"count", func(c *laravelhtmldiff.Config) {
			c.BlockExpressions = []string{"abc"}
			c.Limits.MaxBlockExpressions = 0
		}, htmldiff.ErrTooManyBlockExpressions},
		{"length", func(c *laravelhtmldiff.Config) {
			c.BlockExpressions = []string{"abc"}
			c.Limits.MaxBlockExpressionBytes = 2
		}, htmldiff.ErrBlockExpressionTooLong},
		{"nodes", func(c *laravelhtmldiff.Config) {
			c.BlockExpressions = []string{"abc"}
			c.Limits.MaxRegexNodes = 1
		}, htmldiff.ErrInvalidBlockExpression},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app, err := laravel.New(laravel.Options{
				Packages: []laravel.Package{laravelhtmldiff.New(tc.configure)},
				Env:      config.NewEnv(nil),
			})
			if app != nil || !errors.Is(err, tc.err) {
				t.Fatalf("startup returned %v, want %v", err, tc.err)
			}
		})
	}
}

func TestNilPackage(t *testing.T) {
	t.Parallel()
	var pkg *laravelhtmldiff.Package
	if err := pkg.Register(nil); err == nil || !strings.Contains(err.Error(), "package is nil") {
		t.Fatalf("nil package Register returned %v, want a nil receiver error", err)
	}
	if err := laravelhtmldiff.New().Register(nil); err == nil || !strings.Contains(err.Error(), "registrar is nil") {
		t.Fatalf("nil registrar Register returned %v, want a nil registrar error", err)
	}
	if err := laravelhtmldiff.New().Register(&laravel.Registrar{}); err == nil || !strings.Contains(err.Error(), "environment is nil") {
		t.Fatalf("zero registrar Register returned %v, want a nil environment error", err)
	}
	app, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{pkg},
		Env:      config.NewEnv(nil),
	})
	if app != nil || err == nil || !strings.Contains(err.Error(), "is nil") {
		t.Fatalf("startup returned %v, want nil package error", err)
	}
}

func TestConfigDiffAndDiffer(t *testing.T) {
	t.Parallel()
	cfg := laravelhtmldiff.DefaultConfig()
	cfg.BlockExpressions = []string{`/\d+ Jan/`}
	checkDateDiff(t, cfg.Diff)

	differ, err := cfg.Differ()
	if err != nil {
		t.Fatal(err)
	}
	cloned := cfg.Clone()
	cloned.BlockExpressions[0] = "["
	checkDateDiff(t, cfg.Diff)
	cfg.BlockExpressions[0] = "["
	checkDateDiff(t, differ.Diff)

	exported := differ.Config()
	exported.BlockExpressions[0] = "["
	checkDateDiff(t, differ.Diff)
	if invalid, err := cfg.Differ(); invalid != nil || !errors.Is(err, htmldiff.ErrInvalidBlockExpression) {
		t.Fatalf("invalid config returned (%v, %v), want ErrInvalidBlockExpression", invalid, err)
	}
	if output, err := cfg.Diff("", ""); output != "" || !errors.Is(err, htmldiff.ErrInvalidBlockExpression) {
		t.Fatalf("invalid config diff returned (%q, %v), want ErrInvalidBlockExpression", output, err)
	}
}

func TestNilDiffer(t *testing.T) {
	t.Parallel()
	var differ *laravelhtmldiff.Differ
	if got := differ.Config(); !reflect.DeepEqual(got, laravelhtmldiff.Config{}) {
		t.Fatalf("nil differ Config() = %+v, want zero Config", got)
	}
	if got, err := differ.Diff("old", "new"); got != "" || err == nil || !strings.Contains(err.Error(), "differ is nil") {
		t.Fatalf("nil differ returned (%q, %v), want a nil receiver error", got, err)
	}
}

func TestParallelApplications(t *testing.T) {
	t.Parallel()
	pkg := laravelhtmldiff.New()
	for _, tc := range []struct {
		value string
		want  float64
	}{
		{"0.25", 0.25},
		{"0.75", 0.75},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Parallel()
			app := startApp(t, laravel.Options{
				Packages: []laravel.Package{pkg},
				Env:      config.NewEnv(map[string]string{"HTMLDIFF_REPEATING_WORDS_ACCURACY": tc.value}),
			})
			if got := laravelhtmldiff.ConfigFrom(app.Context(t.Context())).RepeatingWordsAccuracy; got != tc.want {
				t.Fatalf("RepeatingWordsAccuracy = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDifferConcurrentCalls(t *testing.T) {
	t.Parallel()
	cfg := laravelhtmldiff.DefaultConfig()
	cfg.BlockExpressions = []string{`/\d+ Jan/`}
	differ, err := laravelhtmldiff.NewDiffer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			for range i + 1 {
				snapshot := differ.Config()
				snapshot.BlockExpressions[0] = "["
				checkDateDiff(t, differ.Diff)
			}
		})
	}
}

func checkDateDiff(t *testing.T, diff func(string, string) (string, error)) {
	t.Helper()
	const want = `Due<del class="diffmod"> 1 Jan</del><ins class="diffmod"> 2 Jan</ins>`
	if got, err := diff("Due 1 Jan", "Due 2 Jan"); got != want || err != nil {
		t.Fatalf("diff returned (%q, %v), want (%q, nil)", got, err, want)
	}
}
