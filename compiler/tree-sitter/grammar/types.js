import { KEYWORDS } from "./keywords.js";
import { separatedBy } from "./utils.js";

export const RULE_TYPES = {

    // A predefined builtin type.
    //
    // NOTE: keep this list in sync with typechecker/types.go
    //       (BuiltinTypes map).
    builtin_type: $ => choice(
        "@type", // for better error strings only
        
        "i8", "i16", "i32", "i64", "i128", "int",
        "u8", "u16", "u32", "u64", "u128", "uint",
        "f16", "f32", "f64",
        "bool",
        "void",
    ),

    // Pointer type: "*T". The inner type can be any type (including
    // another pointer, so "**i32" is legal).
    pointer_type: $ => seq(
        '*',
        optional(field('is_const', KEYWORDS.const)),
        field('inner', $._type),
    ),

  // Array pointer type: "[*]T". Semantically a pointer that allows
    // pointer arithmetic, to an array of unknown size. It is a distinct
    // type from both "*T" and "*[N]T": the difference is semantic (the
    // types allow different operations), not representation.
    arrayptr_type: $ => seq(
        '[',
        '*',
        ']',
        optional(field('is_const', KEYWORDS.const)),
        field('element', $._type),
    ),

    // Sized array type: "[N]T". N is an integer literal; T is any type.
    // The array owns its storage inline (like int[N] in C).
    array_type: $ => seq(
        '[',
        field('size', $.integer_literal),
        ']',
        field('element', $._type),
    ),

    // First-class function type: "fn(T1, T2) -> R".
    // A value of this type is a pointer to a function.
    function_type: $ => seq(
        KEYWORDS.fn,
        field('parameters', $.function_type_parameter_list),
        '->',
        field('return_type', $._type),
    ),

    function_type_parameter_list: $ => seq(
        '(',
        optional(separatedBy(
            field('parameter', $._type),
            ',',
            true,
        )),
        ')',
    ),

    // Any type.
    _type: $ => choice(
        $.builtin_type,
        $.identifier,
        $.pointer_type,
        $.function_type,
        $.array_type,
        $.arrayptr_type,
    ),
}
