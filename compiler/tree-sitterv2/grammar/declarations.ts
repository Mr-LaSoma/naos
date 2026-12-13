import { NaosRuleGroup, NaosRulesContext } from "./common";
import { KEYWORDS, MISSING, SYMBOLS } from "./tokens";

/**
 * DECLARATION_RULES is the collection of possible declarations
 * rules inside the Naos language.
 */
export const DECLARATION_RULES = {
  // +-----------------------+
  // | Variables declaration |
  // +-----------------------+

  /**
   * _declaration_generic_variable is the unnamed rule that parses
   * the common part of const and var declarations.
   */
  _declaration_generic_variable: ($: NaosRulesContext) => seq(
    field('name', $.literal_identifier),
    optional(field('type', $._type)),
    SYMBOLS.larrow,
    field('value', $._expression),
  ),

  /**
   * _declaration_common_variable is the general rule that parses
   * the declaration of a var.
   *
   * NOTE: is unnamed because it's need to distinguish var declarations
   * declaration or statement.
   */
  _declaration_common_variable: ($: NaosRulesContext) => seq(
    KEYWORDS.var,
    $._declaration_generic_variable,
  ),


  /**
   * _declaration_common_constatn is the general rule that parses
   * the declaration of a const.
   *
   * NOTE: is unnamed because it's need to distinguish const declarations
   * declaration or statement.
   */
  _declaration_common_constant: ($: NaosRulesContext) => seq(
    KEYWORDS.const,
    $._declaration_generic_variable,
  ),

  /**
   * declaration_variable is the named variable that parses var declaration declaration.
   */
  declaration_variable: ($: NaosRulesContext) => $._declaration_common_variable,

  /**
   * declaration_constant is the named variable that parses const declaration declaration.
   */
  declaration_constant: ($: NaosRulesContext) => $._declaration_common_constant,

  // +--------------+
  // | Declarations |
  // +--------------+

  _declaration: ($: NaosRulesContext) => choice(
    MISSING.declaration,
    $.declaration_variable,
    $.declaration_constant
  ),
} satisfies NaosRuleGroup;
