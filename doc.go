// Package htmldiff generates visual HTML diffs using the tokenization and
// matching behavior of ssddanbrown/htmldiff. It uses only the Go standard library.
//
// Use Execute for a one-off diff, New to configure a reusable Diff, or
// ConvertHTMLToListOfWords to inspect the token stream.
//
// Input HTML, including tags and attributes, is preserved. Sanitize untrusted
// HTML before displaying a diff.
package htmldiff
