// +-----------------+
// | Integers RegExp |
// +-----------------+

// DECIMAL

/*
 * @description RegExp string portion to
 * parse decimal digit (from 0 to 9).
 */
const DEC_DIGIT0                    = "[0-9]"

/*
 * @description RegExp string portion to
 * parse decimal digit from 1 to 9.
 *
 * NOTE: made to refuse numbers with 0 before
 * (exclude legacy octal numbers, like: 015)
 */
const DEC_DIGIT                     = "[1-9]"

/*
 * @description RegExp string to parse any
 * decimal number
 *
 * NOTE:: this accepts a single 0 so its not excluded by the
 * DEC_DIGIT (can only be 0 or a non legacy octal).
 * Accepts '_'  between digits.
 */
const DEC_NUMBER                    = `(?:0|${DEC_DIGIT}(?:_?${DEC_DIGIT0})*)`

/*
 * @description RegExp to parse any decimal number
 */
export const REGEXP_DECIMAL_NUMBER  = new RegExp(DEC_NUMBER)



// HEXADECIMAL

/*
 * @description RegExp string portion to parse
 * hexadecimal digit (from 0 to F).
 *
 * NOTE: this regexp is not case sensitive
 */
const HEX_DIGIT                         = "[0-9a-fA-F]"

/*
 * @description RegExp string to parse any
 * hexadecimal number.
 *
 * NOTE: Accepts '_' between digits (not between 0x and first digit)
 */
const HEX_NUMBER                        = `0x${HEX_DIGIT}(?:_?${HEX_DIGIT})*`

/*
 * @description RegExp to parse any hexadecimal number
 */
export const REGEXP_HEXADECIMAL_NUMBER  = new RegExp(HEX_NUMBER)



// OCTAL

/*
 * @description RegExp string portion to parse
 * octal digit (from 0 to 7).
 */
const OCT_DIGIT                     = "[0-7]"

/*
 * @description RegExp string to parse any
 * octal number.
 *
 * NOTE: Accepts '_' between digits (not between 0o and first digit).
 * This regexp doesn't supports legacy octals (like: 015)
 */
const OCT_NUMBER                    = `0o${OCT_DIGIT}(?:_?${OCT_DIGIT})*`

/*
 * @description RegExp to parse any octal number
 */
export const REGEXP_OCTAL_NUMBER    = new RegExp(OCT_NUMBER)



// BINARY

/*
 * @description RegExp string portion to parse
 * binary digit (0 or 1).
 */
const BIN_DIGIT                     = "[01]"

/*
 * @description RegExp string to parse any
 * binary number.
 *
 * NOTE: Accepts '_' between digits (not between 0b and first digit).
 */
const BIN_NUMBER                    = `0b${BIN_DIGIT}(?:_?${BIN_DIGIT})*`

/*
 * @description RegExp to parse any binary number
 */
export const REGEXP_BINARY_NUMBER   = new RegExp(BIN_NUMBER)


// +------------------+
// | Floating Numbers |
// +------------------+

/*
 * @description RegExp string to parse any
 * decimal number
 *
 * NOTE: this  parses even the legacy octals.
 * Accepts '_' between digits.
 */
const DEC_NUMBER0                       = `${DEC_DIGIT0}(?:_?${DEC_DIGIT0})*`

/*
 * @description RegExp string to parse
 * float number with the period.
 */
const FLOAT_NUMBER                      = `${DEC_NUMBER}\\.${DEC_NUMBER0}`

/*
 * @description RegExp to parse any float number
 */
export const REGEXP_FLOAT_NUMBER        = new RegExp(FLOAT_NUMBER)

/*
 * @description RegExp string to parse
 * a float with the exponent.
 */
const FLOAT_NUMBER_EXP                  = `(?:${DEC_NUMBER}|${FLOAT_NUMBER})[eE][+-]?${DEC_NUMBER0}`

/*
 * @description RegExp to parse any number with an exponent
 */
export const REGEXP_FLOAT_NUMBER_EXP    = new RegExp(FLOAT_NUMBER_EXP)


// +------------+
// | Identifier |
// +------------+

/*
 * @description RegExp string to parse an identifier
 */
const IDENTIFIER                = `[_a-zA-Z][_a-zA-Z0-9]*`

/*
 * @description RegExp to parse any identifier
 */
export const REGEXP_IDENTIFIER  = new RegExp(IDENTIFIER)

// +-------+
// | Rules |
// +-------+

export const RULE_LITERALS = {
    integer_literal:    $ => token(choice(
        REGEXP_HEXADECIMAL_NUMBER, REGEXP_OCTAL_NUMBER,
        REGEXP_BINARY_NUMBER, REGEXP_DECIMAL_NUMBER,
    )),

    float_literal:      $ => token(choice(
        REGEXP_FLOAT_NUMBER, REGEXP_FLOAT_NUMBER_EXP,
    )),

    bool_literal: $ => choice("false", "true"),

    identifier: $ => token(REGEXP_IDENTIFIER),

    // for now they are used only by notations so now they are not valid literals
    string_literal: $ => token(seq(
        '"',
        repeat(choice(
            /[^"\\\n]/,
            /\\./,
        )),
        '"',
    )),

    _literal: $ => choice(
        $.integer_literal, $.float_literal,
        $.identifier, $.bool_literal
    ),
}
