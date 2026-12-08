#!/usr/bin/env bash
# gen-vscode-ext.sh — Genera un'estensione VS Code (TextMate only) per Naos
set -euo pipefail

# ══════════════════════════════════════════════════════════════
# CONFIGURAZIONE
# ══════════════════════════════════════════════════════════════
GITHUB_REPO="Mr-LaSoma/naos"
GIT_REF="main"
EXT_NAME="naos"
EXT_VERSION="0.1.0"
EXT_DISPLAY_NAME="Naos Language"
LANG_ID="naos"
FILE_EXT=".ns"

REPO_PARSER_DIR="compiler/tree-sitter"
REPO_HIGHLIGHTS="compiler/tree-sitter/queries/naos/highlights.scm"

VSCODE_EXT_DIR="${VSCODE_EXT_DIR:-$HOME/.vscode/extensions/${EXT_NAME}-${EXT_VERSION}}"
# ══════════════════════════════════════════════════════════════

command -v curl        >/dev/null || { echo "curl required"; exit 1; }
command -v tar         >/dev/null || { echo "tar required";  exit 1; }
command -v npm         >/dev/null || { echo "npm required";  exit 1; }
command -v tree-sitter >/dev/null || { echo "tree-sitter-cli required (npm i -g tree-sitter-cli)"; exit 1; }

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

echo ">> Downloading $GITHUB_REPO@$GIT_REF ..."
curl -fsSL "https://github.com/${GITHUB_REPO}/archive/${GIT_REF}.tar.gz" -o "$WORK/repo.tar.gz"
tar -xzf "$WORK/repo.tar.gz" -C "$WORK"
REPO_DIR=$(find "$WORK" -mindepth 1 -maxdepth 1 -type d | head -1)

echo ">> Building WASM parser (usato solo per estensioni future, i colori usano TextMate) ..."
(
  cd "$REPO_DIR/$REPO_PARSER_DIR"
  tree-sitter generate --abi 14
  tree-sitter build --wasm -o tree-sitter-naos.wasm
)

echo ">> Preparing extension at $VSCODE_EXT_DIR ..."
rm -rf "$VSCODE_EXT_DIR"
mkdir -p "$VSCODE_EXT_DIR/parser" "$VSCODE_EXT_DIR/queries" "$VSCODE_EXT_DIR/syntaxes"

cp "$REPO_DIR/$REPO_PARSER_DIR/tree-sitter-naos.wasm" "$VSCODE_EXT_DIR/parser/"
cp "$REPO_DIR/$REPO_HIGHLIGHTS"                        "$VSCODE_EXT_DIR/queries/highlights.scm"

# ── package.json ──────────────────────────────────────────────
cat > "$VSCODE_EXT_DIR/package.json" <<EOF
{
  "name": "${EXT_NAME}",
  "displayName": "${EXT_DISPLAY_NAME}",
  "description": "Syntax highlighting for ${LANG_ID}",
  "version": "${EXT_VERSION}",
  "publisher": "local",
  "engines": { "vscode": "^1.70.0" },
  "categories": ["Programming Languages"],
  "activationEvents": ["onLanguage:${LANG_ID}"],
  "main": "./extension.js",
  "contributes": {
    "languages": [{
      "id": "${LANG_ID}",
      "aliases": ["${LANG_ID}"],
      "extensions": ["${FILE_EXT}"],
      "configuration": "./language-configuration.json"
    }],
    "grammars": [{
      "language": "${LANG_ID}",
      "scopeName": "source.${LANG_ID}",
      "path": "./syntaxes/${LANG_ID}.tmLanguage.json"
    }]
  },
  "dependencies": {
    "web-tree-sitter": "^0.22.6"
  }
}
EOF

# ── language-configuration.json ───────────────────────────────
cat > "$VSCODE_EXT_DIR/language-configuration.json" <<EOF
{
  "comments": { "lineComment": "//", "blockComment": ["/*", "*/"] },
  "brackets": [["{", "}"], ["[", "]"], ["(", ")"]],
  "colorizedBrackets": { "show": true },
  "autoClosingPairs": [
    { "open": "{", "close": "}" },
    { "open": "[", "close": "]" },
    { "open": "(", "close": ")" },
    { "open": "\"", "close": "\"", "notIn": ["string"] }
  ]
}
EOF

# ── TextMate Grammar (ISPIRATA A GO) ──────────────────────────
cat > "$VSCODE_EXT_DIR/syntaxes/${LANG_ID}.tmLanguage.json" <<'EOF'
{
  "$schema": "https://raw.githubusercontent.com/martinring/tmlanguage/master/tmlanguage.json",
  "name": "Naos",
  "scopeName": "source.naos",
  "patterns": [
    { "include": "#keywords" },
    { "include": "#types" },
    { "include": "#functions" },
    { "include": "#variables" },
    { "include": "#strings" },
    { "include": "#comments" },
    { "include": "#numbers" },
    { "include": "#operators" }
  ],
  "repository": {
    "keywords": {
      "patterns": [{
        "name": "keyword.control.naos",
        "match": "\\b(fn|type|var|return|if|else|while|for|import|from|in|as|let|const|match|package)\\b"
      }]
    },
    "types": {
      "patterns": [
        { "name": "support.type.naos", "match": "\\b(int|float|bool|string|void|char|any)\\b" },
        { "name": "entity.name.type.naos", "match": "\\b([A-Z][a-zA-Z0-9_]*)\\b" }
      ]
    },
    "functions": {
      "patterns": [{ "name": "entity.name.function.naos", "match": "\\b([a-zA-Z_][a-zA-Z0-9_]*)(?=\\s*\\()" }]
    },
    "variables": {
      "patterns": [{ "name": "variable.other.naos", "match": "\\b([a-z_][a-zA-Z0-9_]*)\\b" }]
    },
    "operators": {
      "patterns": [{ "name": "keyword.operator.naos", "match": "(<-|->|<=|>=|==|!=|=|[+\\-*/<>])" }]
    },
    "strings": {
      "name": "string.quoted.double.naos",
      "begin": "\"", "end": "\"",
      "patterns": [{ "name": "constant.character.escape.naos", "match": "\\\\." }]
    },
    "comments": {
      "patterns": [{ "name": "comment.line.double-slash.naos", "match": "//.*$" }]
    },
    "numbers": {
      "patterns": [{ "name": "constant.numeric.naos", "match": "\\b[0-9]+(\\.[0-9]+)?\\b" }]
    }
  }
}
EOF

# ── extension.js (Semantic Tokens DISABILITATI) ───────────────
cat > "$VSCODE_EXT_DIR/extension.js" <<'JSEOF'
const vscode = require('vscode');
const path   = require('path');
const fs     = require('fs');
const Parser = require('web-tree-sitter');

let parser, language, query;

async function activate(context) {
  try {
    await Parser.init();
    const wasmPath  = path.join(context.extensionPath, 'parser', 'tree-sitter-naos.wasm');
    language = await Parser.Language.load(wasmPath);
    parser = new Parser();
    parser.setLanguage(language);

    const queryPath = path.join(context.extensionPath, 'queries', 'highlights.scm');
    query = language.query(fs.readFileSync(queryPath, 'utf8'));

    // ---------------------------------------------------------
    // SEMANTIC TOKENS DISABILITATI
    // I colori sono gestiti in modo stabile dalla TextMate Grammar.
    // Se in futuro vuoi riattivarli, scommenta il blocco sottostante.
    // ---------------------------------------------------------
    
    // const CAPTURE_TO_TOKEN = { ... };
    // const TOKEN_TYPES = [ ... ];
    // const legend = new vscode.SemanticTokensLegend(TOKEN_TYPES, []);
    // const typeIdx = Object.fromEntries(TOKEN_TYPES.map((t, i) => [t, i]));
    //
    // const provider = {
    //   provideDocumentSemanticTokens(document) {
    //     // ... logica di parsing ...
    //   }
    // };
    //
    // context.subscriptions.push(
    //   vscode.languages.registerDocumentSemanticTokensProvider({ language: 'naos' }, provider, legend)
    // );

  } catch (err) {
    console.error("Errore nel caricamento del parser:", err);
  }
}

function deactivate() {
  if (parser) parser.delete();
}

module.exports = { activate, deactivate };
JSEOF

echo ">> Installing dependencies ..."
(
  cd "$VSCODE_EXT_DIR"
  npm install --silent --no-audit --no-fund
)

echo "✅  Extension installed at: $VSCODE_EXT_DIR"
echo "    Riavvia VS Code (Developer: Reload Window) e apri un file .ns"
echo "    I colori ora sono gestiti SOLO dalla TextMate Grammar (stabili e senza sbiadimenti)."