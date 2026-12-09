/**
 * @file Naos grammar for tree-sitter
 * @author Federico-Giuliani Lavinia-Valentini
 * @license MIT
 */

import { RULE_LITERALS } from "./grammar/literals.js";
import { RULE_DECLARATIONS } from "./grammar/declarations.js";
import { RULE_TYPES } from "./grammar/types.js";
import { RULE_EXPRESSIONS } from "./grammar/expressions.js"
import { RULE_STATEMENTS } from "./grammar/statements.js";

export default grammar({
  name: "naos",

  extras: $ => [
    /\s/,
    $._comment,
  ],

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => repeat($._top_level_declaration),

    _comment: $ => token(prec(-1, /\/\/[^\r\n]*/)),

    ...RULE_LITERALS,
    ...RULE_TYPES,
    ...RULE_EXPRESSIONS,
    ...RULE_STATEMENTS,
    ...RULE_DECLARATIONS,
  }
});
