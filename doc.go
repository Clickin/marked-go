// Port of marked v4.3.0 (MIT). See LICENSE.

// Package marked ports the non-pedantic GFM path of markedjs/marked v4.3.0
// (distribution Git blob 29a6c5c771d0a97dd502eb588ff437d2328a1bb4).
// All files track that release: lexer, parser, renderer, slugger, rules and
// helpers follow the corresponding JS sources. Tokenizer is split across
// tokenizer (blocks), list, inline and link; inline tokens render as scanned.
// Email mangling uses decimal entities deterministically. HTML is not sanitized.
package marked
