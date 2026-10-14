export const RULE_STATEMENTS = {
    block_statement: $ => seq(
        '{',
        optional(field("statements", $.block_statements)),
        '}',
    ),

    block_statements: $ => repeat1($._statement),
    
    _statement: $ => choice(
        //$.block_statement,
        $.var_declaration, $.const_declaration
    ),

}
