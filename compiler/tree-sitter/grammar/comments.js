// +----------+
// | Comments |
// +----------+

// RULE_COMMENTS contains only the rule for the line_comment,
// block_comment is currently declared in the tree-sitter scanner
//
// NOTE: comments are put in the 'extra' rule of tree-sitter, so they are able
// to be written everywhere
export const RULE_COMMENTS = {

    // line_comment is the rule that parses the "//" comment.
    // This rule parses two "//" and any characters expect a newline.
    line_comment: $ => token(seq(
        '//',
        /[^\n]*/,
    )),
}
