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
}

/**
 * SYMBOLS is the collection of symbols of the Naos language.
 * They are all raw strings that the grammar can use.
 *
 * NOTE: this should contains every special symbol of the grammar.
 */
export const SYMBOLS = {
}

export function validSymbol(raw_symb) { }
