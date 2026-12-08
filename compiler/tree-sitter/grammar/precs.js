/*
 * @description object with all the binary_expression-precedence
 * pairs in the language.
 */
export const PREC = {
  or: 1, // ||
  and: 2, // &&
  bit_or: 3, // |
  bit_xor: 4, // ^
  bit_and: 5, // &
  equality: 6, // == !=
  comparison: 7, // < <= > >=
  shift: 8, // << >>
  additive: 9, // + -
  multiplicative: 10, // * / %
  unary: 11 // - ~ + !
}
