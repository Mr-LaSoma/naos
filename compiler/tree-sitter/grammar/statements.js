import { KEYWORDS } from "./keywords.js";

export const RULE_STATEMENTS = {
    block_statement: $ => seq(
        '{',
        optional(field("statements", $.block_statements)),
        '}',
    ),

    block_statements: $ => repeat1($._statement),
    

    return_statement: $ => seq(
        KEYWORDS.return,
        optional(field("expression", $._expression)),
        ";"
    ),

    function_call_statement: $ => seq(
        $._function_call_expression_inline,
        ";"
    ),

    assignment_statement: $ => seq(
        field("target", $.identifier),
        '<-',
        field("value", $._expression),
        ';'
    ),

    _statement: $ => choice(
        //$.block_statement,
        $.var_declaration, $.const_declaration,
        $.return_statement, $.function_call_statement,
        $.assignment_statement
    ),
}
