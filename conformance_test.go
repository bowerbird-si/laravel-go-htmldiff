package htmldiff

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const conformanceRoot = "testdata/conformance"

type conformanceCase struct {
	ID               string
	Function         string `json:"fn"`
	Old, New, Text   string
	Accuracy         *float64        `json:"repeating_words_accuracy"`
	IgnoreWhitespace *bool           `json:"ignore_whitespace_differences"`
	OrphanThreshold  *float64        `json:"orphan_match_threshold"`
	Expressions      []string        `json:"block_expressions"`
	OverlapOffset    *int            `json:"overlap_offset"`
	LargeAttribute   bool            `json:"large_attribute"`
	PHPOut           json.RawMessage `json:"php_out"`
	RustOut          json.RawMessage `json:"rust_out"`
}

func TestPHPFixtures(t *testing.T) {
	groups := []string{"edge.json", "options.json", "splitter.json", "upstream.json"}
	for _, dir := range []string{"cases", "fixtures"} {
		files, err := filepath.Glob(filepath.Join(conformanceRoot, dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, file := range files {
			names = append(names, filepath.Base(file))
		}
		if !reflect.DeepEqual(names, groups) {
			t.Fatalf("%s groups = %v, want %v", dir, names, groups)
		}
	}

	total, diverged := 0, 0
	for _, group := range groups {
		var inputs struct{ Cases []conformanceCase }
		var fixtures struct {
			GeneratedBy struct {
				PHP      string
				Packages map[string]string
			} `json:"generated_by"`
			Cases []struct {
				ID  string
				Out json.RawMessage
			}
		}
		readJSON(t, filepath.Join(conformanceRoot, "cases", group), &inputs)
		readJSON(t, filepath.Join(conformanceRoot, "fixtures", group), &fixtures)
		if !strings.HasPrefix(fixtures.GeneratedBy.PHP, "8.4.") ||
			fixtures.GeneratedBy.Packages["ssddanbrown/htmldiff"] != "v2.0.0" {
			t.Fatalf("%s: unexpected provenance %+v", group, fixtures.GeneratedBy)
		}
		if len(inputs.Cases) == 0 || len(inputs.Cases) != len(fixtures.Cases) {
			t.Fatalf("%s: %d inputs and %d fixtures", group, len(inputs.Cases), len(fixtures.Cases))
		}
		for i, input := range inputs.Cases {
			total++
			fixture := fixtures.Cases[i]
			if input.RustOut != nil {
				diverged++
			}
			t.Run(strings.TrimSuffix(group, ".json")+"/"+input.ID, func(t *testing.T) {
				if input.ID == "" || input.ID != fixture.ID {
					t.Fatalf("case ID %q differs from fixture ID %q", input.ID, fixture.ID)
				}
				want := decodeOutput(t, fixture.Out)
				if input.RustOut != nil {
					if recorded := decodeOutput(t, input.PHPOut); !reflect.DeepEqual(recorded, want) {
						t.Fatalf("recorded PHP output %v differs from fixture %v", recorded, want)
					}
					want = decodeOutput(t, input.RustOut)
				}
				actual := evaluateCase(t, input)
				encoded, err := json.Marshal(actual)
				if err != nil {
					t.Fatal(err)
				}
				if got := decodeOutput(t, encoded); !reflect.DeepEqual(got, want) {
					t.Errorf("got %q\nwant %q", got, want)
				}
			})
		}
	}
	if total != 75 || diverged != 5 {
		t.Errorf("got %d cases and %d divergence outputs, want 75 and 5", total, diverged)
	}
}

func readJSON(t *testing.T, path string, out any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func decodeOutput(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func evaluateCase(t *testing.T, c conformanceCase) any {
	t.Helper()
	var result any
	var err error
	switch c.Function {
	case "diff.execute":
		if c.LargeAttribute {
			payload := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("cattestingstring", 10_000)))
			old := `<p data-test="` + payload + `">contnent</p>`
			newHTML := `<p data-test="` + payload + `cat">contnent2</p>`
			html, err := Execute(old, newHTML)
			if err != nil {
				t.Fatal(err)
			}
			return fmt.Sprintf("%x", sha256.Sum256([]byte(html)))
		}
		result, err = Execute(c.Old, c.New)
	case "diff.build":
		diff := New(c.Old, c.New)
		if c.Accuracy != nil {
			diff.RepeatingWordsAccuracy(*c.Accuracy)
		}
		if c.IgnoreWhitespace != nil {
			diff.IgnoreWhitespaceDifferences(*c.IgnoreWhitespace)
		}
		if c.OrphanThreshold != nil {
			diff.OrphanMatchThreshold(*c.OrphanThreshold)
		}
		for _, pattern := range c.Expressions {
			diff.AddBlockExpression(pattern)
		}
		result, err = diff.Build()
	case "word_splitter.split":
		result, err = ConvertHTMLToListOfWords(c.Text, c.Expressions)
	default:
		t.Fatalf("unknown fixture function %q", c.Function)
	}
	if errors.Is(err, ErrOverlappingBlockExpression) {
		var detail *Error
		if !errors.As(err, &detail) {
			t.Fatalf("expected *Error, got %T", err)
		}
		if c.OverlapOffset != nil && detail.Offset != *c.OverlapOffset {
			t.Fatalf("duplicate start byte %d, want %d", detail.Offset, *c.OverlapOffset)
		}
		return map[string]string{"error": "overlapping_block_expression", "expression": detail.Expression}
	}
	if err != nil {
		t.Fatal(err)
	}
	return result
}
