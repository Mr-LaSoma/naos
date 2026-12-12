import { KEYWORDS } from "./keywords.js";
import { separatedBy } from "./utils.js";

export const RULE_DECLARATIONS = {

    // +---------------+
    // | Variable Decl |
    // +---------------+

    // Shared shape of a var and a const declaration. The three forms are:
    //
    //   NAME TYPE           (e.g. "x i32")       -> zero value
    //   NAME TYPE <- VALUE  (e.g. "x i32 <- 5")
    //   NAME <- VALUE       (e.g. "x <- 5")      -> inferred type
    //
    // Fields: name, type (optional), value (optional).
    _generic_variable_declaration: $ => seq(
        field('name', $.identifier),
        choice(
            seq(
                field('type', $._type),
                optional(seq(
                    '<-',
                    field('value', $._expression),
                )),
            ),
            seq(
                '<-',
                field('value', $._expression),
            ),
        ),
        ';',
    ),

    var_declaration: $ => seq(
        KEYWORDS.var,
        $._generic_variable_declaration,
    ),

    const_declaration: $ => seq(
        KEYWORDS.const,
        $._generic_variable_declaration,
    ),

    // +---------------+
    // | Function Decl |
    // +---------------+

    // A function declaration. Every function has a body; the bodyless
    // form ("---") that used to support @extern / @builtin has been
    // removed together with annotations.
    //
    // Fields:
    //   name        - the function name
    //   parameters  - the parameter list
    //   return_type - the return type (after '->')
    //   body        - the block statement
    function_declaration: $ => seq(
        KEYWORDS.fn,
        field('name', $.identifier),
        field('parameters', $.function_declaration_param_list),
        '->',
        field('return_type', $._type),
        field('body', $.block_statement),
    ),

    function_declaration_param_list: $ => seq(
        '(',
        optional(separatedBy(
            field('parameter', $.function_declaration_param),
            ',',
            true,
        )),
        ')',
    ),

    // A single parameter: "[const] NAME TYPE".
    //
    // Fields: is_const (present iff 'const'), name, type.
    function_declaration_param: $ => seq(
        optional(field('is_const', KEYWORDS.const)),
        field('name', $.identifier),
        field('type', $._type),
        optional(seq(
          '<-',
          field('default_value', $._expression)
        )),
    ),

    // +---------------+
    // | Type Decl     |
    // +---------------+

    // Two forms, distinguished by the 'op' field:
    //
    //   type A <- T   alias    : A is another name for T
    //   type B <= T   new type : B is a distinct type built on T
    //
    // Fields: name, op, type.
    type_declaration: $ => seq(
        KEYWORDS.type,
        field('name', $.identifier),
        field('op', choice('<-', '<=')),
        field('type', $._type),
        ';',
    ),

    // +----------------+
    // | Link Directive |
    // +----------------+

    // Four forms:
    //   link "file.c";               -> LinkFile      (file field)
    //   link file "path";            -> LinkFileForced (kind + arg)
    //   link path "dir";             -> LinkPath      (kind + arg)
    //   link flag ["f1", "f2"];      -> LinkFlags     (kind + arg)
    //
    // "file", "path" and "flag" are identifiers, not keywords: the
    // parser validates them, so user code can still use those names.
    link_declaration: $ => seq(
        KEYWORDS.link,
        choice(
            field('file', $.string_literal),
            seq(
                field('kind', $.identifier),
                field('arg', choice($.string_literal, $.link_flag_list)),
            ),
        ),
        ';',
    ),

    link_flag_list: $ => seq(
        '[',
        optional(separatedBy(
            field('flag', $.string_literal),
            ',',
            true,
        )),
        ']',
    ),

    // +------------------+
    // | Extern Directive |
    // +------------------+

    // Two forms:
    //   extern fn NAME(params) -> RET;               (uses Naos name as symbol)
    //   extern "C_NAME" fn NAME(params) -> RET;      (maps to a C symbol)
    //
    // No body: the function is only declared in LLVM. Fields:
    //   c_name      - optional C symbol (string_literal)
    //   name        - Naos name
    //   parameters  - shared with normal functions
    //   return_type - after '->'
    extern_declaration: $ => seq(
        KEYWORDS.extern,
        optional(field('c_name', $.string_literal)),
        field('name', $.identifier),
        field('parameters', $.function_declaration_param_list),
        '->',
        field('return_type', $._type),
        ';',
    ),

    // +--------------+
    // | Declarations |
    // +--------------+

    // for better error strings.
    unknown_declaration: $ => token("@declaration"),

    _top_level_declaration: $ => choice(
        $.unknown_declaration,
        $.var_declaration,
        $.const_declaration,
        $.function_declaration,
        $.type_declaration,
        $.link_declaration,
        $.extern_declaration,
    ),
}
