/**
 * Naos grammar for tree-sitter.
 *
 * @author Federico Giuliani, Lavinia Valentini
 * @license MIT
 *
 * The grammar is split into modules under ./grammar/:
 *   - keywords.js    reserved words
 *   - comments.js    line and block comments
 *   - literals.js    integer / float / bool / string / identifier
 *   - precs.js       binary operator precedence table
 *   - types.js       builtin, pointer, function types
 *   - expressions.js literals, calls, binary / unary / parenthesized
 *   - statements.js  blocks, returns, calls as statements, assignments
 *   - declarations.js vars, consts, functions, type declarations, annotations
 *
 * See the per-module files for the field names of each rule.
 */

import { RULE_LITERALS } from "./grammar/literals.js";
import { RULE_COMMENTS } from "./grammar/comments.js";
import { RULE_DECLARATIONS } from "./grammar/declarations.js";
import { RULE_TYPES } from "./grammar/types.js";
import { RULE_EXPRESSIONS } from "./grammar/expressions.js";
import { RULE_STATEMENTS } from "./grammar/statements.js";

export default grammar({
    name: "naos",

    // Externals are tokens recognized by src/scanner.c. We use one
    // because tree-sitter's regex-based tokens cannot express
    // arbitrary nesting.
    externals: $ => [
        $.block_comment,
    ],

    // Extras are tokens that may appear anywhere between the
    // significant tokens, and that the parser skips automatically.
    //
    // Whitespace and comments are extras: they are lexed (so a
    // highlights query can color them) but they never break parsing
    // and never appear as children of the rules below.
    extras: $ => [
        /[ \t\r\n]/,
        $.line_comment,
        $.block_comment,
    ],

    rules: {
        source_file: $ => repeat($._top_level_declaration),

        ...RULE_COMMENTS,
        ...RULE_LITERALS,
        ...RULE_TYPES,
        ...RULE_EXPRESSIONS,
        ...RULE_STATEMENTS,
        ...RULE_DECLARATIONS,
    }
});
