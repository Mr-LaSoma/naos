import { KEYWORDS } from "./keywords.js";

export const RULE_STATEMENTS = {
    // A block: '{' statements? '}'. The inner list is optional so
    // that "{}" is a valid empty block.
    block_statement: $ => seq(
        '{',
        field('statements', optional($.block_statements)),
        '}',
    ),

    block_statements: $ => repeat1($._statement),

    return_statement: $ => seq(
        KEYWORDS.return,
        field('expression', optional($._expression)),
        ';',
    ),

    // A function call used as a statement. The trailing ';' is what
    // distinguishes it from function_call_expression (which has no
    // ';' of its own).
    function_call_statement: $ => seq(
        $._function_call_expression_inline,
        ';',
    ),

    // Assignment: 'target <- value;'. The target is currently limited
    // to an identifier; if "p <- v" pointers are added later, change
    // this field to _expression.
    assignment_statement: $ => seq(
        field('target', $.identifier),
        '<-',
        field('value', $._expression),
        ';',
    ),

    // for better error strings.
    unknown_statement: $ => token("@statement"),

    // All the statements that can appear inside a block.
    //
    // NOTE: block_statement is intentionally NOT included here. Nested
    // blocks are a future extension: the AST (BodyBlock implements
    // Statement) and the tree-sitter grammar are ready, but the parser,
    // typechecker and codegen do not handle them yet.
    _statement: $ => choice(
        $.unknown_statement,
        $.var_declaration,
        $.const_declaration,
        $.return_statement,
        $.function_call_statement,
        $.assignment_statement,
    ),
}
