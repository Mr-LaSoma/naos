import { separatedBy } from "./utils.js";

export const RULE_EXPRESSIONS = {

    _expression: $ => choice(
        $._literal, $.function_call_expression,
    ),


    // +---------------+
    // | Function Call |
    // +---------------+

    _function_call_expression_inline: $ => seq(
        field("name", $.identifier),
        field("arguments", $.function_call_argument_list)
    ),

    function_call_expression: $ => $._function_call_expression_inline,

    function_call_argument_list: $ => seq(
        '(',
        optional(separatedBy(
            field("argument", $._expression),
            ',',
            true,
        )),
        ')'
    )
   }
