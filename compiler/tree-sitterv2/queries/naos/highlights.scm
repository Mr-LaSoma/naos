;; ================================================================
;; Naos syntax highlighting (tree-sitter)
;; ================================================================

;; ----------------------------------------------------------------
;; Comments
;; ----------------------------------------------------------------

(comment_block) @comment
(comment_line)  @comment


;; ----------------------------------------------------------------
;; Keywords
;; ----------------------------------------------------------------

["var" "const"] @keywords.storage
"fn"            @keywords.function
"return"        @keywords.return
"type"          @keywords.type

[
 "link" "extern"
 "file" "path" "flags"
] @keywords.directive

["true", "false"] @boolean

;; ----------------------------------------------------------------
;; Symbols
;; ----------------------------------------------------------------

[
"*" "/" "%" "+" "-"
"<-" "->"
"!" "~" "&" "^" "|" "<<" ">>"
"<" "<=" ">" ">=" "==" "!="
"||""&&"
] @operator

["(" ")" "[" "]" "{" "}"] @punctuation.bracket
[";" ","]                 @punctuation.delimiter

;; ----------------------------------------------------------------
;; Literals
;; ----------------------------------------------------------------

(literal_integer)    @number
(literal_float)      @number.float
(literal_bool)       @boolean
(literal_string)     @string
(literal_identifier) @variable

;; ----------------------------------------------------------------
;; Expressions
;; ----------------------------------------------------------------

(expression_function_call name: (literal_identifier) @function)

;; ----------------------------------------------------------------
;; Declarations
;; ----------------------------------------------------------------

(declaration_variable type: (literal_identifier) @type)
(declaration_constant type: (literal_identifier) @type)

(declaration_named_function_parameter   type: (literal_identifier) @type)
(declaration_unnamed_function_parameter type: (literal_identifier) @type)
(declaration_normal_function name: (literal_identifier) @function)
(declaration_extern_function name: (literal_identifier) @function)

;; ----------------------------------------------------------------
;; Statements
;; ----------------------------------------------------------------

(statement_function_call            name: (literal_identifier) @function)
(statement_function_call_wsemicolon name: (literal_identifier) @function)

(statement_variable_definition            type: (literal_identifier) @type)
(statement_variable_definition_wsemicolon type: (literal_identifier) @type)
(statement_constant_definition            type: (literal_identifier) @type)
(statement_constant_definition_wsemicolon type: (literal_identifier) @type)

;; ----------------------------------------------------------------
;; Types
;; ----------------------------------------------------------------

(type_builtin) @type.builtin

(type_pointer    element_type: (literal_identifier) @type)
(type_arrpointer element_type: (literal_identifier) @type)
(type_array      element_type: (literal_identifier) @type)

(type_function                return_type: (literal_identifier) @type)
(type_function_parameter_list parameter_type: (literal_identifier) @type)
