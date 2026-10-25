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
        field("expression", $._expression),
        ";"
    ),

    expression_statement: $ => seq(
        field("expression", $._expression),
        ";"
    ),

    _statement: $ => choice(
        //$.block_statement,
        $.var_declaration, $.const_declaration,
        $.return_statement, $.expression_statement,
    ),
}
