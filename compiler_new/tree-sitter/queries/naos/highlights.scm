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
;; Builtin types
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
  ;; declaration / assignment operators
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
;; Identifiers (generic default)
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

(function_declaration_param
  name: (identifier) @variable.parameter)

(function_declaration_param
  type: (identifier) @type)

;; return type in a function declaration
(function_declaration
  return_type: (identifier) @type)

;; ------------------------------------------------------------
;; Annotations (@inline, @extern, ...)
;; ------------------------------------------------------------
(annotation
  "@" @attribute
  name: (identifier) @attribute)

(annotation_argument
  name: (identifier) @variable.parameter)

(annotation_argument
  "=" @operator)

(annotation_argument
  value: (string_literal) @string)

;; ------------------------------------------------------------
;; User-defined types in signatures and declarations
;; ------------------------------------------------------------
(var_declaration
  type: (identifier) @type)

(const_declaration
  type: (identifier) @type)

(type_declaration
  name: (identifier) @type)

(type_declaration
  type: (identifier) @type)

;; pointer inner type
(pointer_type
  inner: (identifier) @type)

;; function type: parameters and return type
(function_type_parameter_list
  (identifier) @type)

(function_type
  return_type: (identifier) @type)
