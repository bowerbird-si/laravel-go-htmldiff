package laravelhtmldiff_test

import (
	"errors"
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

func TestCookbookRecipes(t *testing.T) {
	t.Parallel()

	t.Run("recipe 1 visual revision diff", func(t *testing.T) {
		t.Parallel()
		oldHTML := "<p>Submit the report on Tuesday.</p>"
		newHTML := "<p>Submit the report on Friday.</p>"
		got, err := htmldiff.Execute(oldHTML, newHTML)
		if err != nil {
			t.Fatal(err)
		}
		const want = `<p>Submit the report on <del class="diffmod">Tuesday.</del><ins class="diffmod">Friday.</ins></p>`
		if got != want {
			t.Fatalf("Execute() = %q, want %q", got, want)
		}
	})

	t.Run("recipe 2 block expression dates", func(t *testing.T) {
		t.Parallel()
		diff := htmldiff.New("x 1 Jan 2026", "x 2 Jan 2026").
			AddBlockExpression(`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`)
		first, err := diff.Build()
		if err != nil {
			t.Fatal(err)
		}
		second, err := diff.Build()
		if err != nil {
			t.Fatal(err)
		}
		const want = `x<del class="diffmod"> 1 Jan 2026</del><ins class="diffmod"> 2 Jan 2026</ins>`
		if first != want || second != want {
			t.Fatalf("Build() = (%q, %q), want %q", first, second, want)
		}

		annotated, err := htmldiff.New("<p>Due 1 Jan 2026</p>", "<p>Due 12 Feb 2026</p>").
			AddBlockExpression(`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`).
			Build()
		if err != nil {
			t.Fatal(err)
		}
		const wantDate = `<p>Due<del class="diffmod"> 1 Jan 2026</del><ins class="diffmod"> 12 Feb 2026</ins></p>`
		if annotated != wantDate {
			t.Fatalf("Build() = %q, want %q", annotated, wantDate)
		}
	})

	t.Run("recipe 3 strict whitespace and tuning", func(t *testing.T) {
		t.Parallel()
		strict, err := htmldiff.New("tom jerry", "tom&nbsp;jerry").
			IgnoreWhitespaceDifferences(false).
			Build()
		if err != nil {
			t.Fatal(err)
		}
		const wantStrict = `tom<del class="diffmod">&nbsp;</del><ins class="diffmod">&nbsp;</ins>jerry`
		if strict != wantStrict {
			t.Fatalf("strict = %q, want %q", strict, wantStrict)
		}

		tuned, err := htmldiff.New("one match here", "a match there").
			RepeatingWordsAccuracy(0.5).
			OrphanMatchThreshold(0.2).
			Build()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(tuned, `<del class="diffmod">`) {
			t.Fatalf("tuned = %q, expected diff markup", tuned)
		}
	})

	t.Run("recipe 4 laravel service and route", func(t *testing.T) {
		t.Parallel()
		app := startApp(t, laravel.Options{
			Packages: []laravel.Package{
				laravelhtmldiff.New(func(cfg *laravelhtmldiff.Config) {
					cfg.IgnoreWhitespaceDifferences = false
					cfg.BlockExpressions = []string{`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`}
					cfg.Limits.MaxInputBytes = 512 * 1024
					cfg.Limits.MaxTokens = 100_000
				}),
			},
			Routes: laravel.Routes{
				API: func(route *routing.Router, _ *config.Config) {
					route.Get("/diff", func(r *web.Request) *web.Response {
						html, err := laravelhtmldiff.Diff(r.Context(), "<p>Due 1 Jan 2026</p>", "<p>Due 2 Jan 2026</p>")
						if err != nil {
							return web.Fail(err)
						}
						return web.Text(html)
					})
				},
			},
		})
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://localhost/api/diff", nil))
		const want = `<p>Due<del class="diffmod"> 1 Jan 2026</del><ins class="diffmod"> 2 Jan 2026</ins></p>`
		if recorder.Code != http.StatusOK || recorder.Body.String() != want {
			t.Fatalf("GET /api/diff = (%d, %q), want (200, %q)", recorder.Code, recorder.Body.String(), want)
		}
	})

	t.Run("recipe 5 bounded limits fallback", func(t *testing.T) {
		t.Parallel()
		diffOrFallback := func(oldHTML, newHTML string, maxComparisons int) (string, bool, error) {
			limits := htmldiff.DefaultLimits()
			limits.MaxInputBytes = 256 * 1024
			limits.MaxTokens = 50_000
			limits.MaxMatchComparisons = maxComparisons

			html, err := htmldiff.New(oldHTML, newHTML).
				Limits(limits).
				Build()
			if errors.Is(err, htmldiff.ErrInputTooLarge) ||
				errors.Is(err, htmldiff.ErrTooManyTokens) ||
				errors.Is(err, htmldiff.ErrWorkBudgetExceeded) {
				return "", false, nil
			}
			if err != nil {
				return "", false, err
			}
			return html, true, nil
		}

		repetitive := strings.Repeat("repeat ", 600)
		html, ok, err := diffOrFallback(repetitive+"left", repetitive+"right", 100)
		if err != nil || ok || html != "" {
			t.Fatalf("diffOrFallback = (%q, %v, %v), want (\"\", false, nil)", html, ok, err)
		}
	})

	t.Run("recipe 6 inspect tokenization", func(t *testing.T) {
		t.Parallel()
		limits := htmldiff.DefaultLimits()
		limits.MaxTokens = 100
		tokens, err := htmldiff.ConvertHTMLToListOfWordsWithLimits("a été b", []string{"été"}, limits)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"a", " été", " ", "b"}
		if !reflect.DeepEqual(tokens, want) {
			t.Fatalf("tokens = %q, want %q", tokens, want)
		}
	})
}
