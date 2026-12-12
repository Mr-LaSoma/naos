// Naos external scanner.
//
// Only one external token is defined: a block comment that supports
// nesting, /* /* */ */. Everything else is handled by the grammar.
//
// The scanner needs no persistent state: each call to scan() consumes
// exactly one complete comment in a single pass, so there is no
// in-progress state to serialize. serialize/deserialize are no-ops.

#include "tree_sitter/parser.h"
#include <wctype.h>

enum TokenType {
    BLOCK_COMMENT,
};

bool tree_sitter_naos_external_scanner_scan(
    void *payload,
    TSLexer *lexer,
    const bool *valid_symbols
) {
    (void)payload;

    if (!valid_symbols[BLOCK_COMMENT]) {
        return false;
    }

    while (iswspace(lexer->lookahead)) {
        lexer->advance(lexer, true);
    }

    if (lexer->lookahead != '/') {
        return false;
    }
    lexer->advance(lexer, false);

    if (lexer->lookahead != '*') {
        return false;
    }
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

    lexer->result_symbol = BLOCK_COMMENT;
    return true;
}

void *tree_sitter_naos_external_scanner_create(void) {
    return NULL;
}

void tree_sitter_naos_external_scanner_destroy(void *payload) {
    (void)payload;
}

unsigned tree_sitter_naos_external_scanner_serialize(void *payload, char *buffer) {
    (void)payload;
    (void)buffer;
    return 0;
}

void tree_sitter_naos_external_scanner_deserialize(void *payload, const char *buffer, unsigned length) {
    (void)payload;
    (void)buffer;
    (void)length;
}
