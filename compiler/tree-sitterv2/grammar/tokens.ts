/**
 * KEYWORDS is the collection of keywords of the Naos language.
 * They are all raw strings that the grammar treats as reserved.
 *
 * NOTE: this contains only keywords, not other biltins.
 */
export const KEYWORDS = {
  /**var*/var: "var",
  /**const*/const: "const",
  /**fn*/fn: "fn",
  /**return*/return: "return",
  /**type*/type: "type",
  /**link*/link: "link",
  /**extern*/extern: "extern",
  /**file*/file: "file",
  /**path*/path: "path",
  /**flags*/flags: "flags",

  // true and false keywords are special, because they are keywords
  // that are being treated by the language as literals (see literal_bool)
  /**true*/true: "true",
  /**false*/false: "false",
} as const;

/**
 * SYMBOLS is the collection of symbols of the Naos language.
 * They are all raw strings that the grammar can use.
 *
 * NOTE: this should contains every symbol of the grammar (e.g. '->', '.').
 */
export const SYMBOLS = {
  /****/star: "*",
  /**[*/lbracket: "[",
  /**]*/rbracket: "]",
  /**{*/lbrace: "{",
  /**}*/rbrace: "}",
  /**->*/larrow: "<-",
  /**<-*/rarrow: "->",
  /**<=*/rbig_arrow: "<=",
  /**(*/lparenthesis: "(",
  /**)*/rparenthesis: ")",
  /**,*/comma: ",",
  /**-*/sub: "-",
  /**+*/add: "+",
  /**!*/not: "!",
  /**~*/tilde: "~",
  /**&*/band: "&",
  /**^*/bxor: "^",
  /**|*/bor: "|",
  /**\/*/slash: "/",
  /**%*/mod: "%",
  /**<<*/lshift: "<<",
  /**>>*/rshift: ">>",
  /**<*/less: "<",
  /**<=*/less_equal: "<=",
  /**>*/greater: ">",
  /**>=*/greater_equal: ">=",
  /**==*/equal: "==",
  /**!=*/not_equal: "!=",
  /**||*/or: "||",
  /**&&*/and: "&&",
  /**;*/semicolon: ";",
} as const;

/**
 * MISSING is the collection of tokens that should go on top of
 * generic rules (e.g. _literal) so it makes for better tree-sitter's
 * error strings.
 *
 * NOTE: the strings must always be contained with '<...>' so it won't
 * collide with other rules.
 */
export const MISSING = {
  type: "<type>",
  literal: "<literal>",
  source_file: "<source_file>",
  expression: "<expression>",
  declaration: "<declaration>",
} as const;


/**
 * PRECS is the collection of precedence for prat parsing the expressions
 * of the Naos language.
 */
export const PRECS = {
  /**||*/or: 1,
  /**&&*/and: 2,
  /**|*/bit_or: 3,
  /**^*/bit_xor: 4,
  /**&*/bit_and: 5,
  /**== !=*/equality: 6,
  /**< <= > >=**/comparison: 7,
  /**<< >>*/shift: 8,
  /**+ -*/additive: 9,
  /*** / %*/multiplicative: 10,
  /**- + ! ~*/unary: 11,
} as const;
