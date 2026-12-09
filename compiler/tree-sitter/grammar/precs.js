/**
 * Binary operator precedence, from lowest (1) to highest (12).
 * Higher number = binds tighter. All binary operators are left-associative.
 *
 * This mirrors C. In particular:
 *   - `&&` binds tighter than `||`
 *   - `==`/`!=` bind tighter than `||` but looser than `<`/`<=`
 *   - shifts bind tighter than comparisons
 *   - multiplicative binds tighter than additive
 */
export const PREC = {
    or:             1,  // ||
    and:            2,  // &&
    bit_or:         3,  // |
    bit_xor:        4,  // ^
    bit_and:        5,  // &
    equality:       6,  // == !=
    comparison:     7,  // < <= > >=
    shift:          8,  // << >>
    additive:       9,  // + -
    multiplicative: 10, // * / %
    unary:          11, // - + ! ~
    call:           12, // f(...)   (postfix; not used by the parser today)
}
