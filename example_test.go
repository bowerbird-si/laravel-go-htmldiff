package htmldiff_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-htmldiff"
)

func ExampleExecute() {
	html, err := htmldiff.Execute("<p>Draft</p>", "<p>Approved</p>")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: <p><del class="diffmod">Draft</del><ins class="diffmod">Approved</ins></p>
}

func ExampleDiff_Build() {
	diff := htmldiff.New("Due 1 Jan", "Due 2 Jan").AddBlockExpression(`/\d+ Jan/`)
	html, err := diff.Build()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Due<del class="diffmod"> 1 Jan</del><ins class="diffmod"> 2 Jan</ins>
}

func ExampleConvertHTMLToListOfWords() {
	words, err := htmldiff.ConvertHTMLToListOfWords("<p>Hello!</p>", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%q\n", words)
	// Output: ["<p>" "Hello!" "</p>"]
}
