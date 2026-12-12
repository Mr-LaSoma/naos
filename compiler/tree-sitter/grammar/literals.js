// +-----------------+
// | Integers        |
// +-----------------+

const DEC_DIGIT0 = "[0-9]"
const DEC_DIGIT = "[1-9]"
const DEC_NUMBER = `(?:0|${DEC_DIGIT}(?:_?${DEC_DIGIT0})*)`

export const REGEXP_DECIMAL_NUMBER = new RegExp(DEC_NUMBER)

const HEX_DIGIT = "[0-9a-fA-F]"
const HEX_NUMBER = `0x${HEX_DIGIT}(?:_?${HEX_DIGIT})*`

export const REGEXP_HEXADECIMAL_NUMBER = new RegExp(HEX_NUMBER)

const OCT_DIGIT = "[0-7]"
const OCT_NUMBER = `0o${OCT_DIGIT}(?:_?${OCT_DIGIT})*`

export const REGEXP_OCTAL_NUMBER = new RegExp(OCT_NUMBER)

const BIN_DIGIT = "[01]"
const BIN_NUMBER = `0b${BIN_DIGIT}(?:_?${BIN_DIGIT})*`

export const REGEXP_BINARY_NUMBER = new RegExp(BIN_NUMBER)

// +------------------+
// | Floating Numbers |
// +------------------+

const DEC_NUMBER0 = `${DEC_DIGIT0}(?:_?${DEC_DIGIT0})*`
const FLOAT_NUMBER = `${DEC_NUMBER}\\.${DEC_NUMBER0}`

export const REGEXP_FLOAT_NUMBER = new RegExp(FLOAT_NUMBER)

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

// NOTE: string_literal has been removed together with annotations.
// It was only used by annotation_argument; string values are not
// part of the language yet. Re-add it here (and to _literal) when
// real strings are implemented.
export const RULE_LITERALS = {
    integer_literal: $ => token(choice(
        REGEXP_HEXADECIMAL_NUMBER,
        REGEXP_OCTAL_NUMBER,
        REGEXP_BINARY_NUMBER,
        REGEXP_DECIMAL_NUMBER,
    )),

    float_literal: $ => token(choice(
        REGEXP_FLOAT_NUMBER,
        REGEXP_FLOAT_NUMBER_EXP,
    )),

    bool_literal: $ => choice("false", "true"),

    // String literal: "..." with standard escapes.
    string_literal: $ => token(seq(
        '"',
        repeat(choice(
            /[^"\\\n]/,
            /\\./,
        )),
        '"',
    )),

    identifier: $ => token(REGEXP_IDENTIFIER),

    // for better error strings only.
    unknown_literal: $ => token("@literal"),

    _literal: $ => choice(
        $.unknown_literal,
        $.integer_literal,
        $.float_literal,
        $.identifier,
        $.bool_literal,
        $.string_literal,
    ),
}
