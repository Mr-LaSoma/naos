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

    _type: $ => choice(
        $.builtin_type,
        $.identifier,
        $.pointer_type,
    ),
}
