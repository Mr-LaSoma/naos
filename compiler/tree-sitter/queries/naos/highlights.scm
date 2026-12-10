;; ============================================================
;; Naos syntax highlighting (tree-sitter)
;; ============================================================

;; ------------------------------------------------------------
;; Comments
;; ------------------------------------------------------------
(line_comment)  @comment
(block_comment) @comment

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
  "+" "-" "*" "/" "%"
  "<<" ">>"
  "<" "<=" ">" ">=" "==" "!="
  "&" "|" "^" "&&" "||"
  "!" "~"
  "<-" "->"
] @operator

;; ------------------------------------------------------------
;; Punctuation
;; ------------------------------------------------------------
["(" ")" "{" "}"] @punctuation.bracket
[";" ","]          @punctuation.delimiter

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

(function_declaration
  return_type: (identifier) @type)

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

(pointer_type
  inner: (identifier) @type)

(function_type_parameter_list
  (identifier) @type)

(function_type
  return_type: (identifier) @type)
