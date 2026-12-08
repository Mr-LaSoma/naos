;; ============================================================
;; Naos syntax highlighting (tree-sitter)
;;
;; Capture names follow the nvim-treesitter conventions so that
;; every color scheme picks them up automatically.
;; ============================================================

;; ------------------------------------------------------------
;; Keywords
;; ------------------------------------------------------------
"fn"     @keyword.function
"return" @keyword.return
"type"   @keyword.type
["var" "const"] @keyword.storage

;; ------------------------------------------------------------
;; Builtin types (i8..i128, u8..u128, f16/f32/f64, bool, void)
;; ------------------------------------------------------------
(builtin_type) @type.builtin

;; ------------------------------------------------------------
;; Operators
;; ------------------------------------------------------------
[
  ;; binary arithmetic
  "+" "-" "*" "/" "%"
  ;; shifts
  "<<" ">>"
  ;; comparisons
  "<" "<=" ">" ">=" "==" "!="
  ;; bitwise + logical
  "&" "|" "^" "&&" "||"
  ;; unary
  "!" "~"
  ;; declaration operators
  "<-" "->"
] @operator

;; ------------------------------------------------------------
;; Punctuation
;; ------------------------------------------------------------
["(" ")" "{" "}"] @punctuation.bracket
[";" ","]          @punctuation.delimiter
"---"              @punctuation.special   ; bodyless function marker

;; ------------------------------------------------------------
;; Literals
;; ------------------------------------------------------------
(integer_literal) @number
(float_literal)   @number.float
(bool_literal)    @boolean

;; ------------------------------------------------------------
;; Identifiers
;; (generic default; more specific captures below override it)
;; ------------------------------------------------------------
(identifier) @variable

;; ------------------------------------------------------------
;; Functions
;; ------------------------------------------------------------
(function_declaration
  name: (identifier) @function)

(function_call_expression
  name: (identifier) @function.call)

(function_call_statement
  name: (identifier) @function.call)

;; function parameters: name and type
(function_declaration_param
  name: (identifier) @variable.parameter)

(function_declaration_param
  type: (identifier) @type)

;; ------------------------------------------------------------
;; User-defined types in signatures and declarations
;; ------------------------------------------------------------
(function_declaration
  type: (identifier) @type)

(var_declaration
  type: (identifier) @type)

(const_declaration
  type: (identifier) @type)

(type_declaration
  name: (identifier) @type)

(type_declaration
  type: (identifier) @type)
