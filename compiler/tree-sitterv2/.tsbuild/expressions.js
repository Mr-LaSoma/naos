"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.EXPRESSION_RULES = void 0;
const tokens_1 = require("./tokens");
const utils_1 = require("./utils");
/**
* EXPRESSION_RULES is the collection of rules that parses
 * Naos' expressions.
 */
exports.EXPRESSION_RULES = {
    // +---------------+
    // | Function call |
    // +---------------+
    /**
     * _expression_common_function_call is the common unnamed rule
     * that parses function calls.
     *
     * NOTE: used to distinguish rules as a statement and as an expression.
     */
    _expression_common_function_call: ($) => seq(field('name', $.literal_identifier), field('arguments', $.expression_function_call_arguments_list)),
    /**
     * expression_function_call_arguments_list is the rule that parses
     * the list of arguments of any function call.
     */
    expression_function_call_arguments_list: ($) => (0, utils_1.list_of)(tokens_1.SYMBOLS.lparenthesis, 'arguement', $._expression, tokens_1.SYMBOLS.comma, "can", tokens_1.SYMBOLS.rparenthesis),
    /**
     * expression_function_call is the named rule that parses function
     * calls as an expression.
     *
     * NOTE: see _expression_common_function_call.
     */
    expression_function_call: ($) => $._expression_common_function_call,
    // +-------------------+
    // | Binary expression |
    // +-------------------+
    /**
     * expression_binary is the rule that parses binary expressions
     * with a left expression an operator in between and right expressions.
     */
    expression_binary: ($) => choice($._expression_binary_multiplicative, $._expression_binary_additive, $._expression_binary_shift, $._expression_binary_comparison, $._expression_binary_equality, $._expression_binary_bit_op, $._expression_binary_bool_op),
    /**
     * _expression_binary_multiplicative is the rule that parses multiplicative
     * binary expression.
     */
    _expression_binary_multiplicative: ($) => prec.left(tokens_1.PRECS.multiplicative, seq(field('left', $._expression), field('operator', choice(tokens_1.SYMBOLS.star, tokens_1.SYMBOLS.slash, tokens_1.SYMBOLS.mod)), field('right', $._expression))),
    /**
     * _expression_binary_additive is the rule that parses additive
     * binary expression.
     */
    _expression_binary_additive: ($) => prec.left(tokens_1.PRECS.additive, seq(field('left', $._expression), field('operator', choice(tokens_1.SYMBOLS.add, tokens_1.SYMBOLS.sub)), field('right', $._expression))),
    /**
     * _expression_binary_shift is the rule that parses shift
     * binary expression.
     */
    _expression_binary_shift: ($) => prec.left(tokens_1.PRECS.shift, seq(field('left', $._expression), field('operator', choice(tokens_1.SYMBOLS.lshift, tokens_1.SYMBOLS.rshift)), field('right', $._expression))),
    /**
     * _expression_binary_comparison is the rule that parses comparison
     * binary expression.
     */
    _expression_binary_comparison: ($) => prec.left(tokens_1.PRECS.comparison, seq(field('left', $._expression), field('operator', choice(tokens_1.SYMBOLS.less, tokens_1.SYMBOLS.less_equal, tokens_1.SYMBOLS.greater, tokens_1.SYMBOLS.greater_equal)), field('right', $._expression))),
    /**
     * _expression_binary_equality is the rule that parses equality
     * binary expression.
     */
    _expression_binary_equality: ($) => prec.left(tokens_1.PRECS.equality, seq(field('left', $._expression), field('operator', choice(tokens_1.SYMBOLS.equal, tokens_1.SYMBOLS.not_equal)), field('right', $._expression))),
    /**
     * _expression_binary_bit_op is the rule that parses binary operator
     * binary expression.
     */
    _expression_binary_bit_op: ($) => choice(prec.left(tokens_1.PRECS.bit_and, seq(field('left', $._expression), field('operator', tokens_1.SYMBOLS.band), field('right', $._expression))), prec.left(tokens_1.PRECS.bit_xor, seq(field('left', $._expression), field('operator', tokens_1.SYMBOLS.bxor), field('right', $._expression))), prec.left(tokens_1.PRECS.bit_or, seq(field('left', $._expression), field('operator', tokens_1.SYMBOLS.bor), field('right', $._expression)))),
    /**
     * _expression_binary_bool_op is the rule that parses boolean operator
     * binary expression.
     */
    _expression_binary_bool_op: ($) => choice(prec.left(tokens_1.PRECS.or, seq(field('left', $._expression), field('operator', tokens_1.SYMBOLS.or), field('right', $._expression))), prec.left(tokens_1.PRECS.and, seq(field('left', $._expression), field('operator', tokens_1.SYMBOLS.and), field('right', $._expression)))),
    // +------------------+
    // | Unary expression |
    // +------------------+
    /**
     * expression_unary is the rule that parses an expression prefixed
     * with a unary operator.
     *
     * NOTE: see PREC for the precedence of the expression.
     */
    expression_unary: ($) => prec(tokens_1.PRECS.unary, seq(field('operator', choice(tokens_1.SYMBOLS.sub, tokens_1.SYMBOLS.add, tokens_1.SYMBOLS.not, tokens_1.SYMBOLS.star, tokens_1.SYMBOLS.band)), field('operand', $._expression))),
    // +--------------------------+
    // | Parenthesized expression |
    // +--------------------------+
    /**
     * parenthesized_expression is the rule that parses any expression with
     * parenthesis wrapped around "(...)".
     */
    expression_parenthesized: ($) => seq(tokens_1.SYMBOLS.lparenthesis, field('expression', $._expression), tokens_1.SYMBOLS.rparenthesis),
    // +-------------+
    // | Expressions |
    // +-------------+
    /**
     * _expression is the generic rule that parses any kind of expressions
     * in the Naos language.
     */
    _expression: ($) => choice(tokens_1.MISSING.expression, $.expression_function_call, $.expression_unary, $.expression_parenthesized, $.expression_binary, $._literal),
};
