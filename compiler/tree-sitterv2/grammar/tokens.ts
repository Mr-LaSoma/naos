/**
 * KEYWORDS is the collection of keywords of the Naos language.
 * They are all raw strings that the grammar treats as reserved.
 *
 * NOTE: this contains only keywords, not other biltins.
 */
export const KEYWORDS = {
    var: "var",
    const: "const",
    fn: "fn",
    return: "return",
    type: "type",
    link: "link",
    extern: "extern",

    // true and false keywords are special, because they are keywords
    // that are being treated by the language as literals (see literal_bool)
    true: "true",
    false: "false",
} as const;

/**
 * SYMBOLS is the collection of symbols of the Naos language.
 * They are all raw strings that the grammar can use.
 *
 * NOTE: this should contains every symbol of the grammar (e.g. '->', '.').
 */
export const SYMBOLS = {}

/**
 * MISSING is the collection of tokens that should go on top of
 * generic rules (e.g. _literal) so it makes for better tree-sitter's
 * error strings.
 *
 * NOTE: the strings must always be contained with '<...>' so it won't
 * collide with other rules.
 */
export const MISSING = {
    literal: "<literal>",
}
