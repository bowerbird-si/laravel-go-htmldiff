package htmldiff

import (
	"errors"
	"fmt"
	"math"
)

// Limits bounds resource use for a diff or tokenization call. PHP has no equivalent.
// Start with DefaultLimits to override individual fields. Zero is an explicit limit.
type Limits struct {
	MaxInputBytes           int // Raw bytes per input.
	MaxTokens               int // Emitted tokens per input.
	MaxBlockExpressions     int // Number of configured expressions.
	MaxBlockExpressionBytes int // Raw bytes per expression, including delimiters and flags.
	MaxBlockMatches         int // Cumulative regex match spans (including empty matches) per input.
	MaxRegexNodes           int // Expanded syntax nodes and compiled instructions per expression.
	MaxMatchComparisons     int // Candidate occurrence checks per build.
	MaxMatchWindows         int // Cumulative window index builds and probes per build.
	MaxMatchKeyBytes        int // Cumulative window key bytes concatenated per build.
}

// DefaultLimits returns the standard bounds, including a 4 MiB limit per input.
func DefaultLimits() Limits {
	return Limits{
		MaxInputBytes:           4 * 1024 * 1024,
		MaxTokens:               500_000,
		MaxBlockExpressions:     64,
		MaxBlockExpressionBytes: 4 * 1024,
		MaxBlockMatches:         500_000,
		MaxRegexNodes:           65_536,
		MaxMatchComparisons:     10_000_000,
		MaxMatchWindows:         10_000_000,
		MaxMatchKeyBytes:        64 * 1024 * 1024,
	}
}

// UnlimitedLimits sets each bound to math.MaxInt, analogous to PHP's unbounded
// input. Use it with trusted inputs. The regex engine still has its own limits.
func UnlimitedLimits() Limits {
	return Limits{
		MaxInputBytes:           math.MaxInt,
		MaxTokens:               math.MaxInt,
		MaxBlockExpressions:     math.MaxInt,
		MaxBlockExpressionBytes: math.MaxInt,
		MaxBlockMatches:         math.MaxInt,
		MaxRegexNodes:           math.MaxInt,
		MaxMatchComparisons:     math.MaxInt,
		MaxMatchWindows:         math.MaxInt,
		MaxMatchKeyBytes:        math.MaxInt,
	}
}

func (l Limits) validate() error {
	for _, field := range []struct {
		name  string
		value int
	}{
		{"MaxInputBytes", l.MaxInputBytes},
		{"MaxTokens", l.MaxTokens},
		{"MaxBlockExpressions", l.MaxBlockExpressions},
		{"MaxBlockExpressionBytes", l.MaxBlockExpressionBytes},
		{"MaxBlockMatches", l.MaxBlockMatches},
		{"MaxRegexNodes", l.MaxRegexNodes},
		{"MaxMatchComparisons", l.MaxMatchComparisons},
		{"MaxMatchWindows", l.MaxMatchWindows},
		{"MaxMatchKeyBytes", l.MaxMatchKeyBytes},
	} {
		if field.value < 0 {
			return &Error{Kind: ErrInvalidOption, Name: field.name, Message: "must be nonnegative"}
		}
	}
	return nil
}

func (l Limits) checkInput(side, text string) error {
	if len(text) > l.MaxInputBytes {
		return &Error{Kind: ErrInputTooLarge, Side: side, Actual: len(text), Max: l.MaxInputBytes}
	}
	return nil
}

var (
	// ErrInvalidOption identifies a numeric option outside its supported range.
	ErrInvalidOption = errors.New("invalid option")
	// ErrBlockExpressionTooLong identifies a pattern exceeding the raw byte limit.
	ErrBlockExpressionTooLong = errors.New("block expression too long")
	// ErrInvalidBlockExpression identifies unsupported or oversized regex syntax,
	// corresponding to PHP block-expression compilation failures.
	ErrInvalidBlockExpression = errors.New("invalid block expression")
	// ErrOverlappingBlockExpression identifies duplicate block starts, as in PHP's WordSplitter.
	ErrOverlappingBlockExpression = errors.New("overlapping block expression")
	// ErrInputTooLarge identifies an input exceeding the byte limit.
	ErrInputTooLarge = errors.New("input too large")
	// ErrTooManyTokens identifies an input exceeding the token limit.
	ErrTooManyTokens = errors.New("too many tokens")
	// ErrTooManyBlockExpressions identifies too many configured patterns.
	ErrTooManyBlockExpressions = errors.New("too many block expressions")
	// ErrWorkBudgetExceeded identifies a call exceeding MaxMatchComparisons,
	// MaxMatchWindows, MaxMatchKeyBytes, or MaxBlockMatches.
	ErrWorkBudgetExceeded = errors.New("matching work budget exceeded")
)

// Error describes a diff or tokenizer failure, including equivalents of PHP block errors.
// Use errors.Is for the kind and errors.As for its details.
type Error struct {
	Kind       error  // Sentinel identifying the failure.
	Side       string // Input side, when applicable ("old", "new", or "text").
	Name       string // Name of an invalid numeric option.
	Expression string // Original pattern for invalid expressions or duplicate block starts.
	Offset     int    // Duplicate start byte offset.
	Actual     int    // Observed byte, token, or expression count for count errors.
	Max        int    // Configured limit for count or work errors.
	Message    string // Explanation for invalid options or patterns.
	Err        error  // Underlying regex error, when available.
}

// Error formats the failure and its relevant details.
func (e *Error) Error() string {
	switch e.Kind {
	case ErrInvalidOption:
		return fmt.Sprintf("invalid option %s: %s", e.Name, e.Message)
	case ErrInvalidBlockExpression:
		return fmt.Sprintf("invalid block expression %q: %s", e.Expression, e.Message)
	case ErrOverlappingBlockExpression:
		return fmt.Sprintf("overlapping block expression %q at byte %d", e.Expression, e.Offset)
	case ErrInputTooLarge, ErrTooManyTokens:
		return fmt.Sprintf("%s %s (%d exceeds %d)", e.Side, e.Kind, e.Actual, e.Max)
	case ErrBlockExpressionTooLong, ErrTooManyBlockExpressions:
		return fmt.Sprintf("%s (%d exceeds %d)", e.Kind, e.Actual, e.Max)
	case ErrWorkBudgetExceeded:
		if e.Message != "" {
			return e.Message
		}
		return fmt.Sprintf("matching exceeded the work budget of %d candidate comparisons", e.Max)
	default:
		return fmt.Sprint(e.Kind)
	}
}

// Is reports whether target is this error's kind.
func (e *Error) Is(target error) bool { return target == e.Kind }

// Unwrap returns the underlying error, when present.
func (e *Error) Unwrap() error { return e.Err }
