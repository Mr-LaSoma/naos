import { NaosRuleGroup, NaosRulesContext } from "./common";
import { KEYWORDS, SYMBOLS } from "./tokens";
import { list_of } from "./utils";

/**
 * STATEMENT_RULES is the collection of any possible statement
 * rules inside the Naos language.
 */
export const STATEMENT_RULES = {

  // +-------+
  // | Block |
  // +-------+

  /**
   * statement_block is the rule that parses a block statement.
   */
  statement_block: ($: NaosRulesContext) => list_of(
    SYMBOLS.lbrace,
    'statements', optional($._statement),
    SYMBOLS.semicolon, "must",
    SYMBOLS.rbrace,
  ),

  // +-------------------+
  // | Returns statement |
  // +-------------------+

  /**
   * _statement_common_return is the unnamed rule that parses
   * a return statement.
   */
  _statement_common_return: ($: NaosRulesContext) => seq(
    KEYWORDS.return,
    field('expression', optional($._expression)),
  ),

  /**
   * statement_return is the named rule that parses
   * a return statement.
   *
   * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
   */
  statement_return: ($: NaosRulesContext) => $._statement_common_return,

  /**
   * statement_return_wsemicolon is the named rule that parses
   * a return statement.
   *
   * NOTE: this include the semicolon at the end
   */
  statement_return_wsemicolon: ($: NaosRulesContext) => seq(
    $._statement_common_return,
    SYMBOLS.semicolon,
  ),

  // +---------------------+
  // | Function statements |
  // +---------------------+

  /**
   * statement_function_call is the named rule to parse a function call expression as
   * a statement.
   *
   * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
   */
  statement_function_call: ($: NaosRulesContext) => $._expression_common_function_call,

  /**
   * statement_function_call is the named rule to parse a function call expression as
   * a statement.
   *
   * NOTE: this include the semicolon at the end
   */
  statement_function_call_wsemicolon: ($: NaosRulesContext) => seq(
    $._expression_common_function_call,
    SYMBOLS.semicolon
  ),

  // +---------------------+
  // | Variable statements |
  // +---------------------+

  /**
   * statement_variable_definition is the named rule to parse a variable definition
   * as a statement.
   *
   * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
   */
  statement_variable_definition: ($: NaosRulesContext) => $._declaration_common_variable,

  /**
   * statement_variable_definition is the named rule to parse a variable definition
   * as a statement.
   *
   * NOTE: this include the semicolon at the end
   */
  statement_variable_definition_wsemicolon: ($: NaosRulesContext) => seq(
    $._declaration_common_variable,
    SYMBOLS.semicolon
  ),

  /**
   * statement_constant_definition is the named rule to parse a constant definition
   * as a statement.
   *
   * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
   */
  statement_constant_definition: ($: NaosRulesContext) => $._declaration_common_constant,

  /**
   * statement_constant_definition is the named rule to parse a constant definition
   * as a statement.
   *
   * NOTE: this include the semicolon at the end
   */
  statement_constant_definition_wsemicolon: ($: NaosRulesContext) => seq(
    $._declaration_common_constant,
    SYMBOLS.semicolon,
  ),

  // +------------------------+
  // | Assignement statements |
  // +------------------------+

  /**
   * _statement_common_assign is the unnamed rule to parse a simple assignement
   * statement
   */
  _statement_common_assign: ($: NaosRulesContext) => seq(
    field('variable_name', $.literal_identifier),
    SYMBOLS.rarrow,
    field('value', $._expression),
  ),

  /**
   * statement_assign is the named rule to parse a simple assignement
   * statement
   *
   * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
   */
  statement_assign: ($: NaosRulesContext) => $._statement_common_assign,
  /**
   * statement_assign is the rule to parse a simple assignement
   * statement
   *
   * NOTE: this include the semicolon at the end
   */
  statement_assign_wsemicolon: ($: NaosRulesContext) => seq(
    $._statement_common_assign,
    SYMBOLS.semicolon,
  ),

  /**
   * _statement is the generic statements rule, this contains all the rules
   * to parse statements in the Naos language.
   *
   * NOTE: statement_block is now a valid statement
   */
  _statement: ($: NaosRulesContext) => choice(
    $.statement_block,
    $.statement_assign,
    $.statement_constant_definition,
    $.statement_variable_definition,
    $.statement_function_call,
    $.statement_return,
  ),

} satisfies NaosRuleGroup;
