import { NaosRuleGroup, NaosRulesContext } from "./common";
import { KEYWORDS, MISSING, SYMBOLS } from "./tokens";
import { separated_by } from "./utils";

/**
 * TYPES_RULES is the collection of rules to parse any valid
 * type of Naos language.
 *
 * NOTE: builtins are hardcoded strings.
 */
export const TYPES_RULES = {

  // +----------+
  // | Builtins |
  // +----------+

  /**
   * type_builtin is the rule that parses builtin types.
   */
  type_builtin: ($: NaosRulesContext) => choice( // this should be always on top, to make for better tree-sitter's
    "i8", "i16", "i32", "i64", "i128", "int",
    "u8", "u16", "u32", "u64", "u128", "uint",
    "f16", "f32", "f64",
    "bool", "void",
  ),

  // +----------+
  // | Pointers |
  // +----------+

  /**
   * type_pointer is the rule that parses an normal pointer
   * type.
   *
   * NOTE: the pointer can point to a normal type or a const qualified type.
   */
  type_pointer: ($: NaosRulesContext) => seq(
    SYMBOLS.star,
    optional(field('is_const', KEYWORDS.const)),
    field('element_type', $._type),
  ),

  /**
   * type_arrpointer is the rule that parses an array pointer
   * type.
   *
   * NOTE: the arrpointer can point to a normal type or a const qualified type.
   */
  type_arrpointer: ($: NaosRulesContext) => seq(
    SYMBOLS.lbracket,
    SYMBOLS.star,
    SYMBOLS.rbracket,
    optional(field('is_const', KEYWORDS.const)),
    field('element_type', $._type),
  ),

  // +-------+
  // | Array |
  // +-------+

  /**
   * type_array is the rule that parses sized array type.
   */
  type_array: ($: NaosRulesContext) => seq(
    SYMBOLS.lbracket,
    field('size', $.literal_integer),
    SYMBOLS.rbracket,
    field('element_type', $._type)
  ),

  // +----------+
  // | Function |
  // +----------+

  /**
   * type_function is the rule that parses function pointers.
   *
   * NOTE: in Naos there is no *fn syntax, it's just fn...
   */
  type_function: ($: NaosRulesContext) => seq(
    KEYWORDS.fn,
    field('parameters', $.type_function_parameter_list),
    SYMBOLS.rarrow,
    field('return_type', $._type),
  ),

  /**
   * type_function_parameter_list is the rule that parses function pointer's
   * parameters list.
   */
  type_function_parameter_list: ($: NaosRulesContext) => seq(
    SYMBOLS.lparenthesis,
    optional(separated_by(
      field('parameter_type', $._type),
      ',',
      true,
    )),
    SYMBOLS.rparenthesis,
  ),


  // +-------+
  // | Types |
  // +-------+

  /**
   * _type is the generic rule that contains all the rules to parse
   * all of naos' types.
   */
  _type: ($: NaosRulesContext) => choice(
    // this should be always on top, to make for better tree-sitter's
    // error strings.
    MISSING.type,

    $.type_builtin,
    $.type_pointer,
    $.type_arrpointer,
    $.type_array,
    $.type_function,

    // this is to handle user created types
    $.literal_integer,
  ),
} satisfies NaosRuleGroup;
