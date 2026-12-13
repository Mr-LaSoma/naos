import { NaosRuleGroup, NaosRulesContext } from "./common";
import { MISSING, PRECS, SYMBOLS } from "./tokens";
import { separated_by } from "./utils";

/**
* EXPRESSION_RULES is the collection of rules that parses
 * Naos' expressions.
 */
export const EXPRESSION_RULES = {

  // +---------------+
  // | Function call |
  // +---------------+

  /**
   * _expression_common_function_call is the common unnamed rule
   * that parses function calls.
   *
   * NOTE: used to distinguish rules as a statement and as an expression.
   */
  _expression_common_function_call: ($: NaosRulesContext) => seq(
    field('name', $.literal_identifier),
    field('arguments', $.expression_function_call_arguments_list),
  ),

  /**
   * expression_function_call_arguments_list is the rule that parses
   * the list of arguments of any function call.
   */
  expression_function_call_arguments_list: ($: NaosRulesContext) => seq(
    SYMBOLS.lparenthesis,
    optional(separated_by(
      field('argument', $._expression),
      SYMBOLS.comma,
      true,
    )),
    SYMBOLS.rparenthesis,
  ),

  /**
   * expression_function_call is the named rule that parses function
   * calls as an expression.
   *
   * NOTE: see _expression_common_function_call.
   */
  expression_function_call: ($: NaosRulesContext) => $._expression_common_function_call,

  // +-------------------+
  // | Binary expression |
  // +-------------------+

  /**
   * expression_binary is the rule that parses binary expressions
   * with a left expression an operator in between and right expressions.
   */
  expression_binary: ($: NaosRulesContext) => choice(
    $._expression_binary_multiplicative,
    $._expression_binary_additive,
    $._expression_binary_shift,
    $._expression_binary_comparison,
    $._expression_binary_equality,
    $._expression_binary_bit_op,
    $._expression_binary_bool_op,
  ),

  /**
   * _expression_binary_multiplicative is the rule that parses multiplicative
   * binary expression.
   */
  _expression_binary_multiplicative: ($: NaosRulesContext) => prec.left(PRECS.multiplicative, seq(
    field('left', $._expression),
    field('operator', choice(SYMBOLS.star, SYMBOLS.slash, SYMBOLS.mod)),
    field('right', $._expression),
  )),

  /**
   * _expression_binary_additive is the rule that parses additive
   * binary expression.
   */
  _expression_binary_additive: ($: NaosRulesContext) => prec.left(PRECS.additive, seq(
    field('left', $._expression),
    field('operator', choice(SYMBOLS.add, SYMBOLS.sub)),
    field('right', $._expression),
  )),

  /**
   * _expression_binary_shift is the rule that parses shift
   * binary expression.
   */
  _expression_binary_shift: ($: NaosRulesContext) => prec.left(PRECS.shift, seq(
    field('left', $._expression),
    field('operator', choice(SYMBOLS.lshift, SYMBOLS.rshift)),
    field('right', $._expression),
  )),

  /**
   * _expression_binary_comparison is the rule that parses comparison
   * binary expression.
   */
  _expression_binary_comparison: ($: NaosRulesContext) => prec.left(PRECS.comparison, seq(
    field('left', $._expression),
    field('operator', choice(
      SYMBOLS.less, SYMBOLS.less_equal,
      SYMBOLS.greater, SYMBOLS.greater_equal,
    )),
    field('right', $._expression),
  )),

  /**
   * _expression_binary_equality is the rule that parses equality
   * binary expression.
   */
  _expression_binary_equality: ($: NaosRulesContext) => prec.left(PRECS.equality, seq(
    field('left', $._expression),
    field('operator', choice(SYMBOLS.equal, SYMBOLS.not_equal)),
    field('right', $._expression),
  )),

  /**
   * _expression_binary_bit_op is the rule that parses binary operator
   * binary expression.
   */
  _expression_binary_bit_op: ($: NaosRulesContext) => choice(
    prec.left(PRECS.bit_and, seq(
      field('left', $._expression),
      field('operator', SYMBOLS.band),
      field('right', $._expression),
    )),
    prec.left(PRECS.bit_xor, seq(
      field('left', $._expression),
      field('operator', SYMBOLS.bxor),
      field('right', $._expression),
    )),
    prec.left(PRECS.bit_or, seq(
      field('left', $._expression),
      field('operator', SYMBOLS.bor),
      field('right', $._expression),
    )),
  ),

  /**
   * _expression_binary_bool_op is the rule that parses boolean operator
   * binary expression.
   */
  _expression_binary_bool_op: ($: NaosRulesContext) => choice(
    prec.left(PRECS.or, seq(
      field('left', $._expression),
      field('operator', SYMBOLS.or),
      field('right', $._expression),
    )),
    prec.left(PRECS.and, seq(
      field('left', $._expression),
      field('operator', SYMBOLS.and),
      field('right', $._expression),
    )),
  ),

  // +------------------+
  // | Unary expression |
  // +------------------+

  /**
   * expression_unary is the rule that parses an expression prefixed
   * with a unary operator.
   *
   * NOTE: see PREC for the precedence of the expression.
   */
  expression_unary: ($: NaosRulesContext) => prec(PRECS.unary, seq(
    field('operator', choice(
      SYMBOLS.sub, SYMBOLS.add, SYMBOLS.not,
      SYMBOLS.star, SYMBOLS.band,
    )),
    field('operand', $._expression)
  )),


  // +--------------------------+
  // | Parenthesized expression |
  // +--------------------------+


  /**
   * parenthesized_expression is the rule that parses any expression with
   * parenthesis wrapped around "(...)".
   */
  expression_parenthesized: ($: NaosRulesContext) => seq(
    SYMBOLS.lparenthesis,
    field('expression', $._expression),
    SYMBOLS.rparenthesis,
  ),

  // +-------------+
  // | Expressions |
  // +-------------+

  /**
   * _expression is the generic rule that parses any kind of expressions
   * in the Naos language.
   */
  _expression: ($: NaosRulesContext) => choice(
    MISSING.expression,
    $.expression_function_call,
    $.expression_unary,
    $.expression_parenthesized,
    $.expression_binary,
    $._literal,
  ),
} satisfies NaosRuleGroup;
