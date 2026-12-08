import { KEYWORDS } from "./keywords.js";
import { separatedBy } from "./utils.js";

export const RULE_DECLARATIONS = {

    // +---------------+
    // | Variable Decl |
    // +---------------+

    _generic_variable_declaration: $ => seq(
        field("name", $.identifier),
        choice(
            seq(
                field("type", $._type),
                optional(seq(
                    '<-',
                    field("value", $._expression)
                ))
            ),
            seq(
                '<-',
                field("value", $._expression)
            ),
        ),
        ';'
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

    function_declaration: $ => seq(
        optional(field("annotations", $.annotations_list)),
        KEYWORDS.fn,
        field("name", $.identifier),
        field("parameters", $.function_declaration_param_list),
        '->',
        field("type", $._type),
        choice(
            field("body", $.block_statement),
            '---', // this will be checked in the parser (func definition)
        ),
    ),

    function_declaration_param_list: $ => seq(
        '(',
        optional(separatedBy(
            field("parameter", $.function_declaration_param),
            ',',
            true,
        )),
        ')',
    ),

    function_declaration_param: $ => seq(
        optional(field("is_const", KEYWORDS.const)),
        field("name", $.identifier),
        field("type", $._type),
    ),


    // +---------------+
    // | Type Decl     |
    // +---------------+
    // type A = T;   -> alias: A is another name for T
    // type B :: T;  -> new type: B is a distinct type built on T

    type_declaration: $ => seq(
        KEYWORDS.type,
        field("name", $.identifier),
        choice(
            seq(
                '<-',
                field("type", $._type),
            ),
            seq(
                '<=',
                field("type", $._type),
            ),
        ),
        ';',
    ),

    // +-------------+
    // | Annotations |
    // +-------------+
    
    annotations_list: $ => repeat1($.annotation),

    annotation: $ => seq(
        '@',
        field("name", $.identifier),
        optional(field("argument_list", $.annotation_argument_list)),
    ),

    annotation_argument_list: $ => seq(
        '(',
        optional(separatedBy(
            field("argument", $.annotation_argument),
            ',',
            true,
        )),
        ')',
    ),

    annotation_argument: $ => seq(
        field("name", $.identifier),
        '=',
        field("value", $.string_literal),
    ),

    // +--------------+
    // | Declarations |
    // +--------------+

    _top_level_declaration: $ => choice(
        $.var_declaration, $.const_declaration,
        $.function_declaration, $.type_declaration
    ),
}
