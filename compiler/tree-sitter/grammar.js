/**
 * @file Naos grammar for tree-sitter
 * @author Federico-Giuliani Lavinia-Valentini
 * @license MIT
 */

/*
funzione -> fn NOME(ARGOMENTI) -> TIPO DI RITORNO {}
dichiarazione_funzione -> fn NOME(ARGOMENTI) -> TIPO DI RITORNO ---

variabile -> var NOME : [TIPO] =  VALORE;
costante  -> const NOME : [TIPO] = VALORE;

5
5.13
'C'
"SJHFO"

import PATH


nome_dsadoa: $ => seq(
  isjfsif
  fsfjh,
  sf,
  fs,
  sf,

),


@builtin
fn len(---) -> int ---

len(stringa) <- 

*/

import { RULE_LITERALS } from "./grammar/literals.js";
import { RULE_DECLARATIONS } from "./grammar/declarations.js";
import { RULE_TYPES } from "./grammar/types.js";
import { RULE_EXPRESSIONS } from "./grammar/expressions.js"
import { RULE_STATEMENTS } from "./grammar/statements.js";

export default grammar({
  name: "naos",

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => repeat($._top_level_declaration),

    ...RULE_LITERALS,
    ...RULE_TYPES,
    ...RULE_EXPRESSIONS,
    ...RULE_STATEMENTS,
    ...RULE_DECLARATIONS,
  }
});
