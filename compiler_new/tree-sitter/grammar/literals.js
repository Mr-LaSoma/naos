// +-----------------+
// | Integers        |
// +-----------------+

// DECIMAL

// DECIMAL digit from 0 to 9.
const DEC_DIGIT0 = "[0-9]"

// DECIMAL digit from 1 to 9 (used to exclude legacy octal numbers
// like "015" from being accepted as valid decimal integers).
const DEC_DIGIT = "[1-9]"

// A decimal number. Accepts a single 0, or a non-zero leading digit
// followed by any digits with optional '_' separators between them.
// Rejects "0123" (legacy octal): only "0" or "123" are valid.
const DEC_NUMBER = `(?:0|${DEC_DIGIT}(?:_?${DEC_DIGIT0})*)`

export const REGEXP_DECIMAL_NUMBER = new RegExp(DEC_NUMBER)

// HEXADECIMAL

const HEX_DIGIT = "[0-9a-fA-F]"
const HEX_NUMBER = `0x${HEX_DIGIT}(?:_?${HEX_DIGIT})*`

export const REGEXP_HEXADECIMAL_NUMBER = new RegExp(HEX_NUMBER)

// OCTAL

const OCT_DIGIT = "[0-7]"
const OCT_NUMBER = `0o${OCT_DIGIT}(?:_?${OCT_DIGIT})*`

export const REGEXP_OCTAL_NUMBER = new RegExp(OCT_NUMBER)

// BINARY

const BIN_DIGIT = "[01]"
const BIN_NUMBER = `0b${BIN_DIGIT}(?:_?${BIN_DIGIT})*`

export const REGEXP_BINARY_NUMBER = new RegExp(BIN_NUMBER)

// +------------------+
// | Floating Numbers |
// +------------------+

// Any digit (including 0). Used for the fractional part and the
// exponent, where a leading zero is fine.
const DEC_NUMBER0 = `${DEC_DIGIT0}(?:_?${DEC_DIGIT0})*`

// "1.5", "0.25", ...
const FLOAT_NUMBER = `${DEC_NUMBER}\\.${DEC_NUMBER0}`

export const REGEXP_FLOAT_NUMBER = new RegExp(FLOAT_NUMBER)

// "1e4", "1.5e-3", ...
const FLOAT_NUMBER_EXP = `(?:${DEC_NUMBER}|${FLOAT_NUMBER})[eE][+-]?${DEC_NUMBER0}`

export const REGEXP_FLOAT_NUMBER_EXP = new RegExp(FLOAT_NUMBER_EXP)

// +------------+
// | Identifier |
// +------------+

const IDENTIFIER = `[_a-zA-Z][_a-zA-Z0-9]*`

export const REGEXP_IDENTIFIER = new RegExp(IDENTIFIER)

// +-------+
// | Rules |
// +-------+

export const RULE_LITERALS = {
    // Integers: decimal, hexadecimal, octal, binary. The lexer
    // accepts the token; the *value* is validated by the parser
    // (using big.Int, so the parser does not depend on the width).
    integer_literal: $ => token(choice(
        REGEXP_HEXADECIMAL_NUMBER,
        REGEXP_OCTAL_NUMBER,
        REGEXP_BINARY_NUMBER,
        REGEXP_DECIMAL_NUMBER,
    )),

    // Floats: "1.5", "0.25", "1e4", "1.5e-3". Accepts '_' as a
    // digit separator in both the integer and the fractional part.
    float_literal: $ => token(choice(
        REGEXP_FLOAT_NUMBER,
        REGEXP_FLOAT_NUMBER_EXP,
    )),

    // Booleans: "true" / "false".
    bool_literal: $ => choice("false", "true"),

    // Identifiers: [_a-zA-Z][_a-zA-Z0-9]*.
    identifier: $ => token(REGEXP_IDENTIFIER),

    // String literals. Today only used inside annotation arguments
    // (see annotation_argument in declarations.js), not as a value
    // expression. The lexer is permissive on escapes; the parser
    // (utils.unquote) decodes the standard ones (\" \\ \n \t \r \0)
    // and preserves unknown escapes verbatim.
    string_literal: $ => token(seq(
        '"',
        repeat(choice(
            /[^"\\\n]/,
            /\\./,
        )),
        '"',
    )),

    // Any literal that can be used directly as an expression.
    // A bare identifier is included because in expression position
    // it is a variable reference.
    _literal: $ => choice(
        $.integer_literal,
        $.float_literal,
        $.identifier,
        $.bool_literal,
    ),
}
