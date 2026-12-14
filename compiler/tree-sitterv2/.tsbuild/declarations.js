"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.DECLARATION_RULES = void 0;
const tokens_1 = require("./tokens");
const utils_1 = require("./utils");
/**
 * DECLARATION_RULES is the collection of possible declarations
 * rules inside the Naos language.
 */
exports.DECLARATION_RULES = {
    // +-----------------------+
    // | Variables declaration |
    // +-----------------------+
    /**
     * _declaration_generic_variable is the unnamed rule that parses
     * the common part of const and var declarations.
     */
    _declaration_generic_variable: ($) => seq(field('name', $.literal_identifier), optional(field('type', $._type)), tokens_1.SYMBOLS.larrow, field('value', $._expression)),
    /**
     * _declaration_common_variable is the general rule that parses
     * the declaration of a var.
     *
     * NOTE: is unnamed because it's need to distinguish var declarations
     * declaration or statement.
     */
    _declaration_common_variable: ($) => seq(tokens_1.KEYWORDS.var, $._declaration_generic_variable),
    /**
     * _declaration_common_constatn is the general rule that parses
     * the declaration of a const.
     *
     * NOTE: is unnamed because it's need to distinguish const declarations
     * declaration or statement.
     */
    _declaration_common_constant: ($) => seq(tokens_1.KEYWORDS.const, $._declaration_generic_variable),
    /**
     * declaration_variable is the named variable that parses var declaration declaration.
     */
    declaration_variable: ($) => seq($._declaration_common_variable, tokens_1.SYMBOLS.semicolon),
    /**
     * declaration_constant is the named variable that parses const declaration declaration.
     */
    declaration_constant: ($) => seq($._declaration_common_constant, tokens_1.SYMBOLS.semicolon),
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
    _declaration_function_like: ($) => seq(field('name', $.literal_identifier), field('parameters', $.declaration_function_parameters_list), tokens_1.SYMBOLS.rarrow, field('return_type', $._type)),
    /**
     * declaration_function_parameters_list is the rule that parses
     * a sequence of named parameters wrapped between parenthesis '(...)'.
     */
    declaration_function_parameters_list: ($) => (0, utils_1.list_of)(tokens_1.SYMBOLS.lparenthesis, 'parameter', $.declaration_named_function_parameter, tokens_1.SYMBOLS.comma, "can", tokens_1.SYMBOLS.rparenthesis),
    /**
     * declaration_function_parameters_list is the rule that parses
     * a sequence of unnamed parameters wrapped between parenthesis '(...)'.
     */
    declaration_function_unnamed_parameters_list: ($) => (0, utils_1.list_of)(tokens_1.SYMBOLS.lparenthesis, 'parameter', $.declaration_unnamed_function_parameter, tokens_1.SYMBOLS.comma, "can", tokens_1.SYMBOLS.rparenthesis),
    /**
     * declaration_function_parameter is the rule that parses
     * a named parameter.
     *
     * NOTE: this is the same as declaration_unnamed_function_parameter,
     * but it includes the name of the parameter.
     */
    declaration_named_function_parameter: ($) => seq(optional(field('is_const', tokens_1.KEYWORDS.const)), field('name', $.literal_identifier), field('type', $._type), optional(seq(tokens_1.SYMBOLS.rarrow, field('default_value', $._expression)))),
    /**
     * declaration_unnamed_function_parameter is the rule that parses
     * an unnamed parameter.
     *
     * NOTE: this is the same as declaration_named_function_parameter,
     * but it doesn't includes names.
     */
    declaration_unnamed_function_parameter: ($) => seq(optional(field('is_const', tokens_1.KEYWORDS.const)), field('type', $._type), optional(seq(tokens_1.SYMBOLS.rarrow, field('default_value', $._expression)))),
    /**
     * declaration_normal_function is the named rule that parses
     * a function in the Naos language.
     */
    declaration_normal_function: ($) => seq(tokens_1.KEYWORDS.fn, $._declaration_function_like, field('body', $.statement_block)),
    /**
     * declaration_extern_function is the named rule that parses
     * an extern function in the Naos language.
     */
    declaration_extern_function: ($) => seq(tokens_1.KEYWORDS.extern, $._declaration_function_like, tokens_1.SYMBOLS.semicolon),
    // +-------------------+
    // | Type declarations |
    // +-------------------+
    /**
     * declaration_new_type is the rule that parses a new type definition.
     */
    declaration_new_type: ($) => seq(tokens_1.KEYWORDS.type, field('name', $.literal_identifier), tokens_1.SYMBOLS.rbig_arrow, field('type', $._type), tokens_1.SYMBOLS.semicolon),
    /**
     * declaration_new_type is the rule that parses a new alias definition.
     */
    declaration_alias_type: ($) => seq(tokens_1.KEYWORDS.type, field('name', $.literal_identifier), tokens_1.SYMBOLS.rarrow, field('type', $._type), tokens_1.SYMBOLS.semicolon),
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
    declaration_link_file_directive: ($) => seq(tokens_1.KEYWORDS.link, field('path', $.literal_string), tokens_1.SYMBOLS.semicolon),
    /**
     * declaration_link_path_directive is the rule that parses
     * a link path directive 'link path "..."'.
     */
    declaration_link_path_directive: ($) => seq(tokens_1.KEYWORDS.link, tokens_1.KEYWORDS.path, field('path', $.literal_string), tokens_1.SYMBOLS.semicolon),
    /**
     * declaration_link_flags_directive is the rule that parses
     * a link flags directive 'link flags ["...", ...]'.
     */
    declaration_link_flags_directive: ($) => seq(tokens_1.KEYWORDS.link, tokens_1.KEYWORDS.flags, field('flags', $.literal_array_string), tokens_1.SYMBOLS.semicolon),
    /**
     * declaration_link_spec_file_directive is the rule that parses
     * a link force file directive 'link file "..."'
     *
     * NOTE: the file extension of this ast node won't be checked by the
     * typechecker.
     */
    declaration_link_force_file_directive: ($) => seq(tokens_1.KEYWORDS.link, tokens_1.KEYWORDS.file, field('path', $.literal_string), tokens_1.SYMBOLS.semicolon),
    /**
     * _declaration_link is the generic link declaration rule, this contains every
     * link declaration rules of the language.
     */
    _declaration_link: ($) => choice($.declaration_link_file_directive, $.declaration_link_path_directive, $.declaration_link_flags_directive, $.declaration_link_force_file_directive),
    // +--------------+
    // | Declarations |
    // +--------------+
    /**
     * _declaration is the generic declaration rule, this contains every type of
     * declaration rules.
     */
    _declaration: ($) => choice(
    // this should be always on top, to make for better tree-sitter's
    // error strings.
    tokens_1.MISSING.declaration, $.declaration_variable, $.declaration_constant, $.declaration_alias_type, $.declaration_new_type, $.declaration_normal_function, $.declaration_extern_function, $._declaration_link),
};
