package laravelhtmldiff_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-htmldiff/laravelhtmldiff"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func ExampleConfig_Diff() {
	cfg := laravelhtmldiff.DefaultConfig()
	cfg.BlockExpressions = []string{`/\d+ Jan/`}
	html, err := cfg.Diff("Due 1 Jan", "Due 2 Jan")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Due<del class="diffmod"> 1 Jan</del><ins class="diffmod"> 2 Jan</ins>
}

func ExampleNew() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(nil),
		Packages: []laravel.Package{
			laravelhtmldiff.New(func(cfg *laravelhtmldiff.Config) {
				cfg.Limits.MaxInputBytes = 16_384
			}),
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	html, err := laravelhtmldiff.Diff(ctx, "<p>Draft</p>", "<p>Approved</p>")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: <p><del class="diffmod">Draft</del><ins class="diffmod">Approved</ins></p>
}
