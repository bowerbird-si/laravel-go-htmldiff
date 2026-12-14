package laravelhtmldiff

import (
	"errors"
	"slices"
	"strconv"

	"github.com/bowerbird-si/laravel-go-htmldiff"
	"go.laravel.com/config"
)

// Config holds PHP's Diff options and Go resource limits. Start with
// [DefaultConfig] to use the PHP constructor defaults and default limits.
type Config struct {
	// RepeatingWordsAccuracy sets PHP's repeatingWordsAccuracy
	// (HTMLDIFF_REPEATING_WORDS_ACCURACY, default 1.0).
	RepeatingWordsAccuracy float64

	// IgnoreWhitespaceDifferences sets PHP's ignoreWhitespaceDifferences
	// (HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES, default true).
	IgnoreWhitespaceDifferences bool

	// OrphanMatchThreshold sets PHP's orphanMatchThreshold
	// (HTMLDIFF_ORPHAN_MATCH_THRESHOLD, default 0.0).
	OrphanMatchThreshold float64

	// BlockExpressions lists grouping patterns in the order they would be
	// passed to PHP's Diff::addBlockExpression. Set these in code.
	BlockExpressions []string

	// Limits sets [htmldiff.Limits], which PHP's Diff does not provide.
	// Each field can be set via its corresponding HTMLDIFF_MAX_* variable.
	Limits htmldiff.Limits
}

// DefaultConfig returns PHP's Diff constructor defaults and [htmldiff.DefaultLimits].
func DefaultConfig() Config {
	return Config{
		RepeatingWordsAccuracy:      1,
		IgnoreWhitespaceDifferences: true,
		Limits:                      htmldiff.DefaultLimits(),
	}
}

// Clone copies c, including an independent slice of block expressions.
func (c Config) Clone() Config {
	c.BlockExpressions = slices.Clone(c.BlockExpressions)
	return c
}

// Validate checks numeric options, resource limits, and block expression
// count, length, and compilation using the same rules as [htmldiff.Diff.Build].
func (c Config) Validate() error {
	// Build validates all options and compiles patterns before returning
	// identical inputs. Empty inputs fit every valid input budget.
	_, err := c.Diff("", "")
	return err
}

// Diff runs PHP's Diff::build equivalent with c's settings. Sanitize
// untrusted HTML before displaying the result.
func (c Config) Diff(oldHTML, newHTML string) (string, error) {
	diff := htmldiff.New(oldHTML, newHTML).
		RepeatingWordsAccuracy(c.RepeatingWordsAccuracy).
		IgnoreWhitespaceDifferences(c.IgnoreWhitespaceDifferences).
		OrphanMatchThreshold(c.OrphanMatchThreshold).
		Limits(c.Limits)
	for _, expression := range c.BlockExpressions {
		diff.AddBlockExpression(expression)
	}
	return diff.Build()
}

// Differ validates c and returns a concurrency-safe service for PHP's Diff::build.
func (c Config) Differ() (*Differ, error) {
	return NewDiffer(c)
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	c.RepeatingWordsAccuracy = env.Value("HTMLDIFF_REPEATING_WORDS_ACCURACY", c.RepeatingWordsAccuracy, parseRatio)
	c.IgnoreWhitespaceDifferences = env.Bool("HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES", c.IgnoreWhitespaceDifferences)
	c.OrphanMatchThreshold = env.Value("HTMLDIFF_ORPHAN_MATCH_THRESHOLD", c.OrphanMatchThreshold, parseRatio)
	c.Limits.MaxInputBytes = env.Value("HTMLDIFF_MAX_INPUT_BYTES", c.Limits.MaxInputBytes, parseLimit)
	c.Limits.MaxTokens = env.Value("HTMLDIFF_MAX_TOKENS", c.Limits.MaxTokens, parseLimit)
	c.Limits.MaxBlockExpressions = env.Value("HTMLDIFF_MAX_BLOCK_EXPRESSIONS", c.Limits.MaxBlockExpressions, parseLimit)
	c.Limits.MaxBlockExpressionBytes = env.Value("HTMLDIFF_MAX_BLOCK_EXPRESSION_BYTES", c.Limits.MaxBlockExpressionBytes, parseLimit)
	c.Limits.MaxBlockMatches = env.Value("HTMLDIFF_MAX_BLOCK_MATCHES", c.Limits.MaxBlockMatches, parseLimit)
	c.Limits.MaxRegexNodes = env.Value("HTMLDIFF_MAX_REGEX_NODES", c.Limits.MaxRegexNodes, parseLimit)
	c.Limits.MaxMatchComparisons = env.Value("HTMLDIFF_MAX_MATCH_COMPARISONS", c.Limits.MaxMatchComparisons, parseLimit)
	c.Limits.MaxMatchWindows = env.Value("HTMLDIFF_MAX_MATCH_WINDOWS", c.Limits.MaxMatchWindows, parseLimit)
	c.Limits.MaxMatchKeyBytes = env.Value("HTMLDIFF_MAX_MATCH_KEY_BYTES", c.Limits.MaxMatchKeyBytes, parseLimit)
}

func parseRatio(raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || !(value >= 0 && value <= 1) {
		return 0, errors.New("must be a finite number in [0, 1]")
	}
	return value, nil
}

func parseLimit(raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, errors.New("must be a nonnegative base-10 integer")
	}
	return value, nil
}
