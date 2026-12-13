import { NaosRulesContext } from "./common";

/**
 * Naos grammar for tree-sitter.
 *
 * @author Federico Giuliani, Lavinia Valentini
 * @license MIT
 *
 *
 * NOTE: The grammar is split into modules so its easier to work with it.
 */
export = grammar({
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
    extras: ($: NaosRulesContext) => [
        /[ \t\r\n]/,
        $.comment_block,
        $.comment_line,
    ],

    rules: {
    }
});
