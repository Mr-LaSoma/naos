import { KEYWORDS } from "keywords.js";

export const RULE_DECLARATIONS = {
    _generic_variable_declaration: $ => seq(
        field("name", $.identifier),
        ':',
        choice(
            seq(
                field("type", $._type),
                optional(seq(
                    '=',
                    field("value", $._expression)
                ))
            ),
            seq(
                '=',
                field("value", $._expression)
            ),
        )
    ),

    var_declaration: $ => seq(
        KEYWORDS.var,
        $._generic_variable_declaration,
    ),

    const_declaration: $ => seq(
        KEYWORDS.const,
        $._generic_variable_declaration,
    ),


    _top_level_declaration: $ => choice(
        $.var_declaration, $.const_declaration,
    ),
}
