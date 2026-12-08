import { KEYWORDS } from "./keywords.js";
import { separatedBy } from "./utils.js";

export const RULE_TYPES = {

    builtin_type: $ => choice(
        "i8", "i16", "i32", "i64", "i128", "int",
        "u8", "u16", "u32", "u64", "u128", "uint",
        "f16", "f32", "f64",
        "bool",
        "void",
    ),

    pointer_type: $ => seq(
        '*',
        field("type", $._type),
    ),

    function_type: $ => seq(
        KEYWORDS.fn,
        '(',
        optional(separatedBy(
            field("parameter", $._type),
            ',',
            true,
        )),
        ')',
        '->',
        field("result", $._type),
    ),

    _type: $ => choice(
        $.builtin_type,
        $.identifier,
        $.pointer_type,
        $.function_type,
    ),
}
