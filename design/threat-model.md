# HTML diff threat model

The package compares potentially untrusted HTML revisions inside a host
process. Inputs can contain malformed markup or arbitrary bytes. Grouping
expressions usually come from application configuration and can become
untrusted when an application accepts them from users.

The resources at risk are host CPU, memory, stack space, and the browser
context that displays the resulting HTML.

## Active content in the output

The diff preserves source markup, attributes, and entities. Output can
contain active content from either input, including removed text and
attributes. The renderer uses fixed `ins` and `del` wrappers with
literal `diffins`, `diffdel`, `diffmod`, and `mod` classes. It
copies user-controlled bytes only from input tokens. It performs no
HTML sanitization and makes no guarantee of balanced HTML.

Callers should sanitize the final HTML with an allow-list sanitizer
before displaying diffs of untrusted content. This boundary applies to
byte-identical inputs and to changes composed entirely of tags.

## Pattern compilation and scanning

Untrusted regex source can consume CPU and memory in compilation and
matching. Go's standard-library RE2 engine avoids backtracking and rejects
lookaround and backreferences. Unknown slash-delimited flags fail with
a typed error. The extended-mode preprocessor scans the raw pattern
without backtracking.

The default raw size cap is 4 KiB per pattern and the default count cap
is 64 patterns. The compiler checks an estimated expanded cost of
65,536 nodes before simplification, avoiding large counted-repetition
expansions. It also checks the actual program instruction count against
the same limit. The estimate uses overflow-safe integer arithmetic on
both 32-bit and 64-bit systems. Go's parser can reject some extreme
counts before package checks run. Every expression passes these checks.

Regex scanning runs before tokenization and before the matcher work
counter. RE2's linear-time matching guarantee is for a search, and
repeated nonoverlapping searches can revisit suffixes for some
patterns. Match collection and the block-offset map can also consume
memory proportional to the number of matches under the input and
pattern limits. Zero-width matches are ignored and duplicate nonempty
starts fail explicitly. Prefer trusted patterns and lower input and
pattern limits where callers supply expressions.

## Large or repetitive input

The default bounds are 4 MiB and 500,000 emitted tokens per input.
Tokenizer joins use byte ranges and cached prefix classification so
repeated `&nbsp;` entities do not cause repeated scans of a growing
whitespace token. The matching-block decomposition uses an explicit
stack to keep Go call depth independent of the number of blocks.

Highly repetitive windows can produce many candidate occurrences.
Each candidate check across every width and subrange consumes one
unit of the per-build comparison budget (10,000,000 by default).
The caller may prune frequent keys with repeating-word accuracy.
Window indexing, normalization, regex scanning, and rendering are
outside the comparison counter. Rebuilding indices across subranges
can revisit tokens, so the comparison limit is not a wall-clock
deadline. The byte, token, and regex limits independently constrain
those phases. `UnlimitedLimits` relaxes the package bounds and is
intended for trusted inputs.

## Invalid options and malformed input

Negative limits and non-finite or out-of-range numeric options fail
before any tokenization or equality shortcut. Zero remains an
explicit maximum. Each call owns its traversal and work state.
Configure builders before using them concurrently.

The splitter advances by decoded byte width and retains raw byte
slices. Invalid UTF-8 consumes one byte, and a suffix ending up
inside a multibyte rune fails word classification rather than
panicking or altering the source. Go's regex engine interprets an
invalid byte as U+FFFD for matching, while saved token bytes remain
unchanged. Unicode classification comes from Go 1.27's Unicode 17.0
tables and is independent of the HTML structure or tag syntax.

The conformance and contract tests cover malformed entities and tags,
duplicate blocks, zero-width and multibyte spans, regex budgets,
resource validation order, and concurrent calls. Bounded fuzz targets
exercise diffing, splitting, and grouping with arbitrary strings.
