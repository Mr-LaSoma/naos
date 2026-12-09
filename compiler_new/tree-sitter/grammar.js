/**
 * Naos grammar for tree-sitter.
 *
 * @author Federico Giuliani, Lavinia Valentini
 * @license MIT
 *
 * The grammar is split into modules under ./grammar/:
 *   - keywords.js    reserved words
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
import { RULE_DECLARATIONS } from "./grammar/declarations.js";
import { RULE_TYPES } from "./grammar/types.js";
import { RULE_EXPRESSIONS } from "./grammar/expressions.js";
import { RULE_STATEMENTS } from "./grammar/statements.js";

export default grammar({
    name: "naos",

    rules: {
        source_file: $ => repeat($._top_level_declaration),

        ...RULE_LITERALS,
        ...RULE_TYPES,
        ...RULE_EXPRESSIONS,
        ...RULE_STATEMENTS,
        ...RULE_DECLARATIONS,
    }
});
