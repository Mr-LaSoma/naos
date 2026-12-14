"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.STATEMENT_RULES = void 0;
const tokens_1 = require("./tokens");
const utils_1 = require("./utils");
/**
 * STATEMENT_RULES is the collection of any possible statement
 * rules inside the Naos language.
 */
exports.STATEMENT_RULES = {
    // +-------+
    // | Block |
    // +-------+
    /**
     * statement_block is the rule that parses a block statement.
     */
    statement_block: ($) => (0, utils_1.list_of)(tokens_1.SYMBOLS.lbrace, 'statements', optional($._statement), tokens_1.SYMBOLS.semicolon, "must", tokens_1.SYMBOLS.rbrace),
    // +-------------------+
    // | Returns statement |
    // +-------------------+
    /**
     * _statement_common_return is the unnamed rule that parses
     * a return statement.
     */
    _statement_common_return: ($) => seq(tokens_1.KEYWORDS.return, field('expression', optional($._expression))),
    /**
     * statement_return is the named rule that parses
     * a return statement.
     *
     * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
     */
    statement_return: ($) => $._statement_common_return,
    /**
     * statement_return_wsemicolon is the named rule that parses
     * a return statement.
     *
     * NOTE: this include the semicolon at the end
     */
    statement_return_wsemicolon: ($) => seq($._statement_common_return, tokens_1.SYMBOLS.semicolon),
    // +---------------------+
    // | Function statements |
    // +---------------------+
    /**
     * statement_function_call is the named rule to parse a function call expression as
     * a statement.
     *
     * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
     */
    statement_function_call: ($) => $._expression_common_function_call,
    /**
     * statement_function_call is the named rule to parse a function call expression as
     * a statement.
     *
     * NOTE: this include the semicolon at the end
     */
    statement_function_call_wsemicolon: ($) => seq($._expression_common_function_call, tokens_1.SYMBOLS.semicolon),
    // +---------------------+
    // | Variable statements |
    // +---------------------+
    /**
     * statement_variable_definition is the named rule to parse a variable definition
     * as a statement.
     *
     * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
     */
    statement_variable_definition: ($) => $._declaration_common_variable,
    /**
     * statement_variable_definition is the named rule to parse a variable definition
     * as a statement.
     *
     * NOTE: this include the semicolon at the end
     */
    statement_variable_definition_wsemicolon: ($) => seq($._declaration_common_variable, tokens_1.SYMBOLS.semicolon),
    /**
     * statement_constant_definition is the named rule to parse a constant definition
     * as a statement.
     *
     * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
     */
    statement_constant_definition: ($) => $._declaration_common_constant,
    /**
     * statement_constant_definition is the named rule to parse a constant definition
     * as a statement.
     *
     * NOTE: this include the semicolon at the end
     */
    statement_constant_definition_wsemicolon: ($) => seq($._declaration_common_constant, tokens_1.SYMBOLS.semicolon),
    // +------------------------+
    // | Assignement statements |
    // +------------------------+
    /**
     * _statement_common_assign is the unnamed rule to parse a simple assignement
     * statement
     */
    _statement_common_assign: ($) => seq(field('variable_name', $.literal_identifier), tokens_1.SYMBOLS.rarrow, field('value', $._expression)),
    /**
     * statement_assign is the named rule to parse a simple assignement
     * statement
     *
     * NOTE: this doesn't include the semicolon at the end (see wsemicolon version)
     */
    statement_assign: ($) => $._statement_common_assign,
    /**
     * statement_assign is the rule to parse a simple assignement
     * statement
     *
     * NOTE: this include the semicolon at the end
     */
    statement_assign_wsemicolon: ($) => seq($._statement_common_assign, tokens_1.SYMBOLS.semicolon),
    /**
     * _statement is the generic statements rule, this contains all the rules
     * to parse statements in the Naos language.
     *
     * NOTE: statement_block is now a valid statement
     */
    _statement: ($) => choice($.statement_block, $.statement_assign, $.statement_constant_definition, $.statement_variable_definition, $.statement_function_call, $.statement_return),
};
