// ============================================================
// Comments
// ============================================================
//
// Two forms, both modeled on C:
//
//   // line comment           (until end of line)
//   /* block comment */       (non-nested: the first "*/" closes it)
//
// They are declared as tree-sitter "extras" in grammar.js, so they
// are lexed (and therefore highlightable) but never become
// significant children of the surrounding rules.
//
// NOTE: nested block comments (/* /* */ */) are NOT supported, as in C.
// If Rust-style nesting is wanted later, this requires an external
// scanner and a small change in grammar.js.

export const RULE_COMMENTS = {

    // "//" followed by any characters except a newline. The trailing
    // newline is left to the whitespace rule, so two consecutive
    // line comments are two tokens, not one.
    line_comment: $ => token(seq(
        '//',
        /[^\n]*/,
    )),

    // "/*" ... "*/". The regex does not match the terminator inside
    // the body, so the lexer will scan until the first "*/".
    // - [^*]*         anything that is not a '*'
    // - \*+           one or more '*' (may be the start of "*/")
    // - ([^/*][^*]*\*+)*
    //                 "not a '*' or '/', then non-'*' chars, then '*'s";
    //                 this is the standard "non-greedy until */" pattern
    block_comment: $ => token(seq(
        '/*',
        /[^*]*\*+([^/*][^*]*\*+)*/,
        '/',
    )),
}
