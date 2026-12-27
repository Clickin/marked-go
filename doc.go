// Port of marked v4.3.0 (MIT). See LICENSE.
// Distribution Git blob 29a6c5c771d0a97dd502eb588ff437d2328a1bb4.

// Package marked converts GitHub Flavored Markdown to HTML in pure Go.
// It follows the non-pedantic GFM mode of markedjs/marked v4.3.0.
// Email addresses are mangled deterministically using decimal entities.
//
// Use [Parse] with the zero value of [Options] for default rendering.
// Set Options.Breaks to render soft line breaks as <br>, or use
// [WalkBlocks] to inspect blocks without rendering HTML.
//
// # Untrusted input
//
// [Parse] passes through raw HTML and does not filter unsafe URLs.
// Sanitize the resulting HTML before displaying untrusted Markdown.
// Neither [Escape] nor Options.EscapeRawText is a sanitizer.
// [Parse] and [WalkBlocks] panic if nesting or expansion limits are exceeded.
package marked
