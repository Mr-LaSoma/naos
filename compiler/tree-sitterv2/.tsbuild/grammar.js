"use strict";
const declarations_1 = require("./declarations");
const expressions_1 = require("./expressions");
const literals_1 = require("./literals");
const statements_1 = require("./statements");
const types_1 = require("./types");
module.exports = grammar({
    /**
     * Name is the name that tree-sitter gives to the language.
     *
     * NOTE: this will effect generated code by tree-sitter.
     */
    name: "naos",
    /**
     * Externals are rules defined in the src/scanner.c.
     *
     * NOTE: for block_comment we must use and external c function,
     * because tree-sitter's regex based tokens cannot parse
     * arbitrary comment nesting.
     */
    externals: ($) => [
        $.comment_block,
        $.comment_line,
    ],
    /**
     * Extras are rules that may appear anywhere between other significant
     * rules, and that the tree-sitter parser skips automatically.
     */
    extras: ($) => [
        /[ \t\r\n]/,
        $.comment_block,
        $.comment_line,
    ],
    rules: {
        source_file: ($) => repeat($._declaration),
        ...declarations_1.DECLARATION_RULES,
        ...expressions_1.EXPRESSION_RULES,
        ...literals_1.LITERALS_RULES,
        ...types_1.TYPES_RULES,
        ...statements_1.STATEMENT_RULES,
    }
});
