import { NaosRuleGroup, NaosRulesContext } from "./common";
import { KEYWORDS, MISSING, SYMBOLS } from "./tokens";
import { list_of } from "./utils";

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
    optional(seq(
      SYMBOLS.larrow,
      field('value', $._expression),
    )),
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
  declaration_variable: ($: NaosRulesContext) => seq(
    $._declaration_common_variable,
    SYMBOLS.semicolon,
  ),

  /**
   * declaration_constant is the named variable that parses const declaration declaration.
   */
  declaration_constant: ($: NaosRulesContext) => seq(
    $._declaration_common_constant,
    SYMBOLS.semicolon,
  ),

  // +----------------------+
  // | Function declaration |
  // +----------------------+

  /**
   * _declaration_function_like is the unnamed rule that parses
   * any function like syntax 'name(params) -> type'.
   * 
   * NOTE: this doesn't includes any keyword prefix, and any rule
   * after the return type, so it's compatible.
   */
  _declaration_function_like: ($: NaosRulesContext) => seq(
    field('name', $.literal_identifier),
    field('parameters', $.declaration_function_parameters_list),
    SYMBOLS.rarrow,
    field('return_type', $._type),
  ),

  /**
   * declaration_function_parameters_list is the rule that parses
   * a sequence of named parameters wrapped between parenthesis '(...)'.
   */
  declaration_function_parameters_list: ($: NaosRulesContext) => list_of(
    SYMBOLS.lparenthesis,
    'parameter', $.declaration_named_function_parameter,
    SYMBOLS.comma, "can",
    SYMBOLS.rparenthesis,
  ),

  /**
   * declaration_function_parameters_list is the rule that parses
   * a sequence of unnamed parameters wrapped between parenthesis '(...)'.
   */
  declaration_function_unnamed_parameters_list: ($: NaosRulesContext) => list_of(
    SYMBOLS.lparenthesis,
    'parameter', $.declaration_unnamed_function_parameter,
    SYMBOLS.comma, "can",
    SYMBOLS.rparenthesis,
  ),

  /**
   * declaration_function_parameter is the rule that parses
   * a named parameter.
   * 
   * NOTE: this is the same as declaration_unnamed_function_parameter,
   * but it includes the name of the parameter.
   */
  declaration_named_function_parameter: ($: NaosRulesContext) => seq(
    optional(field('is_const', KEYWORDS.const)),
    field('name', $.literal_identifier),
    field('type', $._type),

    optional(seq(
      SYMBOLS.rarrow,
      field('default_value', $._expression)
    ))
  ),

  /**
   * declaration_unnamed_function_parameter is the rule that parses
   * an unnamed parameter.
   * 
   * NOTE: this is the same as declaration_named_function_parameter,
   * but it doesn't includes names.
   */
  declaration_unnamed_function_parameter: ($: NaosRulesContext) => seq(
    optional(field('is_const', KEYWORDS.const)),
    field('type', $._type),

    optional(seq(
      SYMBOLS.rarrow,
      field('default_value', $._expression)
    ))
  ),

  /**
   * declaration_normal_function is the named rule that parses
   * a function in the Naos language.
   */
  declaration_normal_function: ($: NaosRulesContext) => seq(
    KEYWORDS.fn,
    $._declaration_function_like,
    field('body', $.statement_block),
  ),

  /**
   * declaration_extern_function is the named rule that parses
   * an extern function in the Naos language.
   */
  declaration_extern_function: ($: NaosRulesContext) => seq(
    KEYWORDS.extern,
    $._declaration_function_like,
    SYMBOLS.semicolon,
  ),

  // +-------------------+
  // | Type declarations |
  // +-------------------+

  /**
   * declaration_new_type is the rule that parses a new type definition.
   */
  declaration_new_type: ($: NaosRulesContext) => seq(
    KEYWORDS.type,
    field('name', $.literal_identifier),
    SYMBOLS.rbig_arrow,
    field('type', $._type),
    SYMBOLS.semicolon,
  ),

  /**
   * declaration_new_type is the rule that parses a new alias definition.
   */
  declaration_alias_type: ($: NaosRulesContext) => seq(
    KEYWORDS.type,
    field('name', $.literal_identifier),
    SYMBOLS.rarrow,
    field('type', $._type),
    SYMBOLS.semicolon,
  ),

  // +------------------+
  // | Link Declaration |
  // +------------------+

  /**
   * declaration_link_file_directive is the rule that parses
   * a normal link directive 'link "..."'.
   * 
   * NOTE: in the typechecker this ast node will be checked
   * by the extension of the file.
   */
  declaration_link_file_directive: ($: NaosRulesContext) => seq(
    KEYWORDS.link,
    field('path', $.literal_string),
    SYMBOLS.semicolon,
  ),

  /**
   * declaration_link_path_directive is the rule that parses
   * a link path directive 'link path "..."'.
   */
  declaration_link_path_directive: ($: NaosRulesContext) => seq(
    KEYWORDS.link,
    KEYWORDS.path,
    field('path', $.literal_string),
    SYMBOLS.semicolon,
  ),

  /**
   * declaration_link_flags_directive is the rule that parses
   * a link flags directive 'link flags ["...", ...]'.
   */
  declaration_link_flags_directive: ($: NaosRulesContext) => seq(
    KEYWORDS.link,
    KEYWORDS.flags,
    field('flags', $.literal_array_string),
    SYMBOLS.semicolon,
  ),

  /**
   * declaration_link_spec_file_directive is the rule that parses
   * a link force file directive 'link file "..."'
   * 
   * NOTE: the file extension of this ast node won't be checked by the
   * typechecker.
   */
  declaration_link_force_file_directive: ($: NaosRulesContext) => seq(
    KEYWORDS.link,
    KEYWORDS.file,
    field('path', $.literal_string),
    SYMBOLS.semicolon,
  ),

  /**
   * _declaration_link is the generic link declaration rule, this contains every
   * link declaration rules of the language.
   */
  _declaration_link: ($: NaosRulesContext) => choice(
    $.declaration_link_file_directive,
    $.declaration_link_path_directive,
    $.declaration_link_flags_directive,
    $.declaration_link_force_file_directive,
  ),

  // +--------------+
  // | Declarations |
  // +--------------+

  /**
   * _declaration is the generic declaration rule, this contains every type of
   * declaration rules.
   */
  _declaration: ($: NaosRulesContext) => choice(
    // this should be always on top, to make for better tree-sitter's
    // error strings.
    MISSING.declaration,

    $.declaration_variable,
    $.declaration_constant,
    $.declaration_alias_type,
    $.declaration_new_type,
    $.declaration_normal_function,
    $.declaration_extern_function,
    $._declaration_link
  ),
} satisfies NaosRuleGroup;
