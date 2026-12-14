import { NaosRuleGroup, NaosRulesContext } from "./common";
import { KEYWORDS, MISSING, SYMBOLS } from "./tokens";
import { list_of, separated_by } from "./utils";

// +----------+
// | Integers |
// +----------+

/**
 * DECIAMAL RULES
 *
 * those are the regexp rules to parse any decimal integers, they are devided
 * into 3 strings and 1 regexp.
 *
 * - DEC_DIGIT0        -> decimal digits from 0 to 9.
 * - DEC_DIGIT1        -> decimal digits from 1 to 9.
 * - DEC_NUMBER        -> rule to parse decimal numbers.
 * - REGEXP_DEC_NUMBER -> regexp of DEC_NUMBER.
 */

const DEC_DIGIT0 = "[0-9]";
const DEC_DIGIT1 = "[1-9]";
const DEC_NUMBER = `(?:0|${DEC_DIGIT1}(?:_?${DEC_DIGIT0})*)`;
export const REGEXP_DEC_NUMBER = new RegExp(DEC_NUMBER);


/**
 * HEXADECIMAL RULES
 *
 * those are the regexp rules to parse any hexadecimal integers, they are devided
 * into 2 strings and 1 regexp
 *
 * - HEX_DIGIT0        -> hexadecimal digits from 0 to A (case unsensitive).
 * - HEX_NUMBER        -> rule to parse hexadecimal numbers.
 * - REGEXP_HEX_NUMBER -> regexp of HEX_NUMBER.
 */

const HEX_DIGIT0 = "[0-9a-fA-F]";
const HEX_NUMBER = `0x${HEX_DIGIT0}(?:_?${HEX_DIGIT0})`;
export const REGEXP_HEX_NUMBER = new RegExp(HEX_NUMBER);


/**
 * OCTAL RULES
 *
 * those are the regexp rules to parse any octal integers, they are devided
 * into 2 strings and 1 regexp
 *
 * - OCT_DIGIT0        -> octal digits from 0 to A.
 * - OCT_NUMBER        -> rule to parse octal numbers.
 * - REGEXP_OCT_NUMBER -> regexp of OCT_NUMBER.
 *
 * NOTE: Naos doesn't support legacy octal numbers, using legacy actal
 * notation will result into an error.
 */

const OCT_DIGIT0 = "[0-7]";
const OCT_NUMBER = `0o${OCT_DIGIT0}(?:_?${OCT_DIGIT0})*`;
export const REGEXP_OCT_NUMBER = new RegExp(OCT_NUMBER);


/**
 * BINARY RULES
 *
 * those are the regexp rules to parse any binary integers, they are devided
 * into 2 strings and 1 regexp
 *
 * - BIN_DIGIT0        -> binary digits.
 * - BIN_NUMBER        -> rule to parse binary numbers.
 * - REGEXP_BIN_NUMBER -> regexp of BIN_NUMBER.
 */

const BIN_DIGIT0 = "[01]"
const BIN_NUMBER = `0b${BIN_DIGIT0}(?:_?${BIN_DIGIT0})*`
export const REGEXP_BIN_NUMBER = new RegExp(BIN_NUMBER);

// +-------+
// | Float |
// +-------+

/**
 * FLOATING RULES
 * 
 * those are the regexp rules to parse any floating point number, they are devided
 * into 3 strings and 2 regexp
 * 
 * - DEC_NUMBER0             -> DEC_NUMBER that can start with a 0.
 * - FLOAT_NUMBER            -> rule to parse normal floating point number.
 * - FLOAT_NUMBER_EXP        -> rule to parse exponent floating point number.
 * - REGEXP_FLOAT_NUMBER     -> regexp of FLOAT_NUMBER.
 * - REGEXP_FLOAT_NUMBER_EXP -> regexp of FLOAT_NUMBER_EXP
 */

const DEC_NUMBER0 = `${DEC_DIGIT0}(?:_?${DEC_DIGIT0})`;
const FLOAT_NUMBER = `${DEC_NUMBER}\\.${DEC_NUMBER0}`;
const FLOAT_NUMBER_EXP = `(?:${DEC_NUMBER}|${FLOAT_NUMBER})[eE][+-]?${DEC_NUMBER0}`;
export const REGEXP_FLOAT_NUMBER = new RegExp(FLOAT_NUMBER);
export const REGEXP_FLOAT_NUMBER_EXP = new RegExp(FLOAT_NUMBER_EXP);


// +------------+
// | Identifier |
// +------------+

/**
 * IDENTIFIER RULES
 * 
 * those are the regexp rules to parse any identifier, they are devided
 * into 1 string and 1 regexp.
 * 
 * - IDENTIFIER        -> rule to parse any valid identifier.
 * - REGEXP_IDENTIFIER -> regexp of IDENTIFIER.
 */

const IDENTIFIER = `[_a-zA-Z][_a-zA-Z0-9]*`;
export const REGEXP_IDENTIFIER = new RegExp(IDENTIFIER);


/**
 * LITERALS_RULES is the collection of possible literals in
 * the Naos language.
 *
 * NOTE: most of them are just choices of regexp.
 */
export const LITERALS_RULES = {
  // +----------+
  // | Integers |
  // +----------+

  /**
   * literal_integer is the rule that parse any kind of
   * syntax for integers literal.
   *
   * NOTE: octal legacy notation is not supported (by design).
   */
  literal_integer: ($: NaosRulesContext) => choice(
    field("is_hex", REGEXP_HEX_NUMBER),
    field("is_oct", REGEXP_OCT_NUMBER),
    field("is_bin", REGEXP_BIN_NUMBER),

    // this should stay at the bottom, so it won't catch
    // 0 without a suffixed ('x', 'o', 'b').
    field("is_dec", REGEXP_DEC_NUMBER),
  ),

  // +--------+
  // | Floats |
  // +--------+

  /**
   * literal_float is the rule that parses any kind of
   * floating point number syntax.
   * 
   * NOTE: in Naos point syntaxs (.0, 1., ecc...) are not supported.
   */
  literal_float: ($: NaosRulesContext) => choice(
    field("is_norm", REGEXP_FLOAT_NUMBER),
    field("is_exp", REGEXP_FLOAT_NUMBER_EXP),
  ),

  // +-------+
  // | Bools |
  // +-------+

  /**
   * literal_bool is the rule that parse any kind of
   * syntax for boolean literals
   *
   * NOTE: see true and false KEYWORDS
   */
  literal_bool: ($: NaosRulesContext) => choice(
    field("is_true", KEYWORDS.true),
    field("is_false", KEYWORDS.false),
  ),

  // +---------+
  // | Strings |
  // +---------+

  /**
   * _literal_string_unquoted is the rule that parses any kind of
   * valid string element.
   *
   * NOTE: this doesn't includes quotes
   */
  _literal_string_unquoted: ($: NaosRulesContext) => repeat1(choice(
    token.immediate(prec(1, /[^"\\\n]+/)),
    token.immediate(/\\./),
  )),

  /**
   * literal_string is the rule that parses any kind of valid
   * string inside the Naos language.
   */
  literal_string: ($: NaosRulesContext) => seq(
    '"',
    optional(field("unquoted", $._literal_string_unquoted)),
    '"',
  ),

  // +-------+
  // | Array |
  // +-------+

  /**
   * literal_array is the rule that parses any array literal.
   */
  literal_array: ($: NaosRulesContext) => list_of(
    SYMBOLS.lbracket,
    'element', $._expression,
    SYMBOLS.comma, "can",
    SYMBOLS.rbracket,
  ),

  /**
   * literal_array_string is the rule that parses an array literal
   * containing only strings literals.
   */
  literal_array_string: ($: NaosRulesContext) => list_of(
    SYMBOLS.lbracket,
    'element', $.literal_string,
    SYMBOLS.comma, "can",
    SYMBOLS.rbracket,
  ),

  // +------------+
  // | Identifier |
  // +------------+


  /**
   * literal_identifier is the rule that parses any kind of valid
   * identifier inside the Naos language.
   * 
   * NOTE: techincally '_' is a valid identifier.
   */
  literal_identifier: ($: NaosRulesContext) => token(REGEXP_IDENTIFIER),

  // +----------+
  // | Literals |
  // +----------+

  /**
   * _literal is the generic literals rule, this contains every type of
   * literal rules.
   */
  _literal: ($: NaosRulesContext) => choice(
    // this should be always on top, to make for better tree-sitter's
    // error strings.
    MISSING.literal,

    $.literal_integer,
    $.literal_float,
    $.literal_bool,
    $.literal_string,
    $.literal_array,
    $.literal_identifier,
  ),
} satisfies NaosRuleGroup;
