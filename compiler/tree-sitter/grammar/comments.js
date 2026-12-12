// ============================================================
// Comments
// ============================================================
//
// Two forms, both modeled on C:
//
//   // line comment           (until end of line)
//
// They are declared as tree-sitter "extras" in grammar.js, so they
// are lexed (and therefore highlightable) but never become
// significant children of the surrounding rules.

export const RULE_COMMENTS = {

    // "//" followed by any characters except a newline. The trailing
    // newline is left to the whitespace rule, so two consecutive
    // line comments are two tokens, not one.
    line_comment: $ => token(seq(
        '//',
        /[^\n]*/,
    )),
}
