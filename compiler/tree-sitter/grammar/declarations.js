import { KEYWORDS } from "./keywords.js";
import { separatedBy } from "./utils.js";

export const RULE_DECLARATIONS = {

    // +---------------+
    // | Variable Decl |
    // +---------------+

    // Shared shape of a var and a const declaration. The three forms are:
    //
    //   NAME TYPE           (e.g. "x i32")       -> zero value
    //   NAME TYPE <- VALUE  (e.g. "x i32 <- 5")
    //   NAME <- VALUE       (e.g. "x <- 5")      -> inferred type
    //
    // Fields: name, type (optional), value (optional).
    _generic_variable_declaration: $ => seq(
        field('name', $.identifier),
        choice(
            seq(
                field('type', $._type),
                optional(seq(
                    '<-',
                    field('value', $._expression),
                )),
            ),
            seq(
                '<-',
                field('value', $._expression),
            ),
        ),
        ';',
    ),

    var_declaration: $ => seq(
        KEYWORDS.var,
        $._generic_variable_declaration,
    ),

    const_declaration: $ => seq(
        KEYWORDS.const,
        $._generic_variable_declaration,
    ),

    // +---------------+
    // | Function Decl |
    // +---------------+

    // A function declaration, optionally preceded by annotations.
    //
    // Fields:
    //   annotations - the annotations list, if any
    //   name        - the function name
    //   parameters  - the parameter list
    //   return_type - the return type (after '->')
    //   body        - the block statement, OR the literal '---' for a
    //                 bodyless function (used by @extern)
    function_declaration: $ => seq(
        optional(field('annotations', $.annotations_list)),
        KEYWORDS.fn,
        field('name', $.identifier),
        field('parameters', $.function_declaration_param_list),
        '->',
        field('return_type', $._type),
        choice(
            field('body', $.block_statement),
            '---',
        ),
    ),

    function_declaration_param_list: $ => seq(
        '(',
        optional(separatedBy(
            field('parameter', $.function_declaration_param),
            ',',
            true,
        )),
        ')',
    ),

    // A single parameter: "[const] NAME TYPE".
    //
    // Fields: is_const (present iff 'const'), name, type.
    function_declaration_param: $ => seq(
        optional(field('is_const', KEYWORDS.const)),
        field('name', $.identifier),
        field('type', $._type),
    ),

    // +---------------+
    // | Type Decl     |
    // +---------------+

    // Two forms, distinguished by the 'op' field:
    //
    //   type A <- T   alias    : A is another name for T
    //   type B <= T   new type : B is a distinct type built on T
    //
    // Fields: name, op, type.
    type_declaration: $ => seq(
        KEYWORDS.type,
        field('name', $.identifier),
        field('op', choice('<-', '<=')),
        field('type', $._type),
        ';',
    ),

    // +-------------+
    // | Annotations |
    // +-------------+

    annotations_list: $ => repeat1($.annotation),

    // An annotation: "@name" or "@name(args...)".
    //
    // Fields: name, arguments (optional).
    annotation: $ => seq(
        '@',
        field('name', $.identifier),
        optional(field('arguments', $.annotation_argument_list)),
    ),

    annotation_argument_list: $ => seq(
        '(',
        optional(separatedBy(
            field('argument', $.annotation_argument),
            ',',
            true,
        )),
        ')',
    ),

    // A single annotation argument: 'name = "string"'.
    //
    // Fields: name, value.
    annotation_argument: $ => seq(
        field('name', $.identifier),
        '=',
        field('value', $.string_literal),
    ),

    // +--------------+
    // | Declarations |
    // +--------------+

    _top_level_declaration: $ => choice(
        $.var_declaration,
        $.const_declaration,
        $.function_declaration,
        $.type_declaration,
    ),
}
