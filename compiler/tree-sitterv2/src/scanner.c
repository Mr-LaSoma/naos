// Naos external scanner.

#include "tree_sitter/parser.h"
#include <wctype.h>

enum TokenType {
    COMMENT_BLOCK,
    COMMENT_LINE,
};

// parse_comment_block is the function called when trying
// to scanner a comment block.
static bool parse_comment_block(TSLexer *lexer) {
    // handles the '*' after the '/'
    lexer->advance(lexer, false);

    int depth = 1;
    while (depth > 0) {
        if (lexer->eof(lexer)) {
            return false;
        }

        if (lexer->lookahead == '*') {
            lexer->advance(lexer, false);
            if (lexer->lookahead == '/') {
                lexer->advance(lexer, false);
                depth--;
            }
        } else if (lexer->lookahead == '/') {
            lexer->advance(lexer, false);
            if (lexer->lookahead == '*') {
                lexer->advance(lexer, false);
                depth++;
            }
        } else {
            lexer->advance(lexer, false);
        }
    }

    lexer->result_symbol = COMMENT_BLOCK;
    return true;
}

// parse_comment_line is the function called when trying
// to scanner a comment line.
static bool parse_comment_line(TSLexer *lexer) {
    // handles the '/' after the '/'
    lexer->advance(lexer, false);

    while (!lexer->eof(lexer) && lexer->lookahead != '\n') {
        lexer->advance(lexer, false);
    }

    lexer->result_symbol = COMMENT_LINE;
    return true;
}

// tree_sitter_naos_external_scanner_scan is the function called by
// tree-sitter when he expects an external rule,
// Here we dispatch our comment parser methods
//
// NOTE: we have to skip white spaces before
bool tree_sitter_naos_external_scanner_scan(void *payload, TSLexer *lexer, const bool *valid_symbols) {
    (void)payload;

    while (iswspace(lexer->lookahead)) {
        lexer->advance(lexer, true);
    }

    if (lexer->lookahead == '/') {
        lexer->advance(lexer, false);

        if (valid_symbols[COMMENT_BLOCK] && lexer->lookahead == '*') {
            return parse_comment_block(lexer);
        }
        if (valid_symbols[COMMENT_LINE] && lexer->lookahead == '/') {
            return parse_comment_line(lexer);
        }
    }

    return false;
}

// tree_sitter_naos_external_scanner_create is the function
// called when creating the external scanner.
void *tree_sitter_naos_external_scanner_create(void) {
    return NULL;
}

// tree_sitter_naos_external_scanner_destroy is the function
// called when destronying the external scanner.
void tree_sitter_naos_external_scanner_destroy(void *payload) {
    (void)payload;
}

// tree_sitter_naos_external_scanner_serialize is the function needed
// to serialize the state of the scanner so that it can be used in the
// incremental parsing.
unsigned tree_sitter_naos_external_scanner_serialize(void *payload, char *buffer) {
    (void)payload;
    (void)buffer;
    return 0;
}

// tree_sitter_naos_external_scanner_deserialize is the function needed
// to deserialize the state of the scanner so that it can be used in the
// incremental parsing.
void tree_sitter_naos_external_scanner_deserialize(void *payload, const char *buffer, unsigned length) {
    (void)payload;
    (void)buffer;
    (void)length;
}
