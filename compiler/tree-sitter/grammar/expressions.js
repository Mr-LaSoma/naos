import { separatedBy } from "./utils.js";

export const RULE_EXPRESSIONS = {

    _expression: $ => choice(
        $._literal, $.function_call_expression,
    ),


    // +---------------+
    // | Function Call |
    // +---------------+

    function_call_expression: $ => seq(
        field("name", $.identifier),
        field("arguments", $.function_call_argument_list)
    ),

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
