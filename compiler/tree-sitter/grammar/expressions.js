import { PREC } from "./precs.js";
import { separatedBy } from "./utils.js";

export const RULE_EXPRESSIONS = {
    // for better error strings.
    unknown_expression: $ => token("@expression"),

    // Any expression. Note that a bare identifier is part of _literal
    // (via _literal -> identifier), so it does not need a case here.
    _expression: $ => choice(
        $.unknown_expression,
        $._literal,
        $.function_call_expression,
        $.binary_expression,
        $.parenthesized_expression,
        $.unary_expression,
        $.array_expression,
    ),

    // +---------------+
    // | Function Call |
    // +---------------+

    // The shared shape of a function call, used both as an expression
    // ("x <- f(a);") and as a statement ("f(a);").
    //
    // Fields: name, arguments.
    _function_call_expression_inline: $ => seq(
        field('name', $.identifier),
        field('arguments', $.function_call_argument_list),
    ),

    function_call_expression: $ => $._function_call_expression_inline,

    function_call_argument_list: $ => seq(
        '(',
        optional(separatedBy(
            field('argument', $._expression),
            ',',
            true,
        )),
        ')',
    ),

    // +------------------+
    // | Array Literal    |
    // +------------------+

    // "[e1, e2, ...]". The length is the number of elements; the
    // element type follows the normal literal inference rules (int by
    // default, or the hint from the surrounding context).
    array_expression: $ => seq(
        '[',
        optional(separatedBy(
            field('element', $._expression),
            ',',
            true,
        )),
        ']',
    ),

    // +------------------+
    // | Binary Operation |
    // +------------------+

    // All binary operators are left-associative. See precs.js for the
    // numeric precedence values.
    binary_expression: $ => choice(
        prec.left(PREC.multiplicative, seq(
            field('left', $._expression),
            field('operator', choice('*', '/', '%')),
            field('right', $._expression),
        )),
        prec.left(PREC.additive, seq(
            field('left', $._expression),
            field('operator', choice('+', '-')),
            field('right', $._expression),
        )),
        prec.left(PREC.shift, seq(
            field('left', $._expression),
            field('operator', choice('<<', '>>')),
            field('right', $._expression),
        )),
        prec.left(PREC.comparison, seq(
            field('left', $._expression),
            field('operator', choice('<', '<=', '>', '>=')),
            field('right', $._expression),
        )),
        prec.left(PREC.equality, seq(
            field('left', $._expression),
            field('operator', choice('==', '!=')),
            field('right', $._expression),
        )),
        prec.left(PREC.bit_and, seq(
            field('left', $._expression),
            field('operator', '&'),
            field('right', $._expression),
        )),
        prec.left(PREC.bit_xor, seq(
            field('left', $._expression),
            field('operator', '^'),
            field('right', $._expression),
        )),
        prec.left(PREC.bit_or, seq(
            field('left', $._expression),
            field('operator', '|'),
            field('right', $._expression),
        )),
        prec.left(PREC.or, seq(
            field('left', $._expression),
            field('operator', '||'),
            field('right', $._expression),
        )),
        prec.left(PREC.and, seq(
            field('left', $._expression),
            field('operator', '&&'),
            field('right', $._expression),
        )),
    ),

    // +------------------+
    // | Unary Expression |
    // +------------------+

    unary_expression: $ => prec(PREC.unary, seq(
        field('operator', choice('-', '+', '!', '~', '*', '&')),
        field('operand', $._expression)
    )),

    // +------------------------+
    // | Parenthesis Expression |
    // +------------------------+

    parenthesized_expression: $ => seq(
        '(',
        field('inner', $._expression),
        ')'
    ),
}
