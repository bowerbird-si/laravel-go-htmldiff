// Ported from ssddanbrown/htmldiff v2.0.0 (src/Diff.php, b7bc848b, MIT License).

package htmldiff

import "slices"

// Diff is a reusable HTML diff builder corresponding to PHP's Diff.
// Use New to construct it. Configure it before calling Build concurrently.
type Diff struct {
	oldHTML, newHTML string
	accuracy         float64
	ignoreWhitespace bool
	orphanThreshold  float64
	blockExpressions []string
	limits           Limits
}

// New creates a builder using the defaults of PHP's Diff constructor.
func New(oldHTML, newHTML string) *Diff {
	return &Diff{
		oldHTML: oldHTML, newHTML: newHTML, accuracy: 1,
		ignoreWhitespace: true, limits: DefaultLimits(),
	}
}

// Execute generates a diff using the defaults, like PHP's Diff::excecute.
func Execute(oldHTML, newHTML string) (string, error) {
	return New(oldHTML, newHTML).Build()
}

// Clone copies the builder so it can be configured independently.
func (d *Diff) Clone() *Diff {
	clone := *d
	clone.blockExpressions = slices.Clone(d.blockExpressions)
	return &clone
}

// RepeatingWordsAccuracy sets PHP's repeatingWordsAccuracy (default 1.0).
// Build requires a finite value between 0 and 1 inclusive.
func (d *Diff) RepeatingWordsAccuracy(value float64) *Diff {
	d.accuracy = value
	return d
}

// IgnoreWhitespaceDifferences sets PHP's ignoreWhitespaceDifferences (default true).
func (d *Diff) IgnoreWhitespaceDifferences(ignore bool) *Diff {
	d.ignoreWhitespace = ignore
	return d
}

// OrphanMatchThreshold sets PHP's orphanMatchThreshold (default 0.0).
// Build requires a finite value between 0 and 1 inclusive.
func (d *Diff) OrphanMatchThreshold(value float64) *Diff {
	d.orphanThreshold = value
	return d
}

// AddBlockExpression appends a grouping pattern, like PHP's Diff::addBlockExpression.
// It accepts raw Go regex syntax or /pattern/flags with i, m, s, u, and x.
func (d *Diff) AddBlockExpression(expression string) *Diff {
	d.blockExpressions = append(d.blockExpressions, expression)
	return d
}

// Limits overrides the default resource bounds. PHP has no equivalent.
func (d *Diff) Limits(limits Limits) *Diff {
	d.limits = limits
	return d
}

// Build generates annotated HTML, like PHP's Diff::build. Repeated and concurrent
// calls are safe once configuration is complete. The output preserves input HTML,
// including active content. Sanitize untrusted HTML before displaying the result.
func (d *Diff) Build() (string, error) {
	if err := d.limits.validate(); err != nil {
		return "", err
	}
	for _, option := range []struct {
		name  string
		value float64
	}{
		{"repeating_words_accuracy", d.accuracy},
		{"orphan_match_threshold", d.orphanThreshold},
	} {
		if !(option.value >= 0 && option.value <= 1) {
			return "", &Error{Kind: ErrInvalidOption, Name: option.name, Message: "must be finite and in [0, 1]"}
		}
	}

	expressions, err := compileExpressions(d.blockExpressions, d.limits)
	if err != nil {
		return "", err
	}
	if err := d.limits.checkInput("old", d.oldHTML); err != nil {
		return "", err
	}
	if err := d.limits.checkInput("new", d.newHTML); err != nil {
		return "", err
	}
	if d.oldHTML == d.newHTML {
		return d.newHTML, nil
	}

	old, err := split(d.oldHTML, expressions, d.limits, "old")
	if err != nil {
		return "", err
	}
	newWords, err := split(d.newHTML, expressions, d.limits, "new")
	if err != nil {
		return "", err
	}
	finder := newMatchFinder(old, newWords, d.accuracy, d.ignoreWhitespace, d.limits.MaxMatchComparisons)
	matches, err := finder.findMatchingBlocks()
	if err != nil {
		return "", err
	}
	return render(old, newWords, removeOrphans(old, newWords, matches, d.orphanThreshold)), nil
}
