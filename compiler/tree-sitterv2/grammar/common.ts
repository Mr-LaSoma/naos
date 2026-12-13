/**
 * NaosTreeSitterRules if the collection of all the rules that
 * the naos' grammar has.
 *
 * NOTE: this is used to create the context that handles autocomplitions
 * for any rules.
 */
export type NaosTreeSitterRules =
  | "source_file"

  // +----------+
  // | Literals |
  // +----------+
  | "literal_integer"
  | "literal_float"
  | "literal_bool"
  | "_literal_string_unquoted"
  | "literal_string"
  | "literal_array"
  | "literal_identifier"
  | "_literal"

  // +-------+
  // | Types |
  // +-------+
  | "type_builtin"
  | "type_pointer"
  | "type_arrpointer"
  | "type_array"
  | "type_function"
  | "type_function_parameter_list"
  | "_type"

  // +-------------+
  // | Expressions |
  // +-------------+
  | "_expression_common_function_call"
  | "expression_function_call_arguments_list"
  | "expression_function_call"
  | "expression_binary"
  | "_expression_binary_multiplicative"
  | "_expression_binary_additive"
  | "_expression_binary_shift"
  | "_expression_binary_comparison"
  | "_expression_binary_equality"
  | "_expression_binary_bit_op"
  | "_expression_binary_bool_op"
  | "expression_unary"
  | "expression_parenthesized"
  | "_expression"

  // +--------------+
  // | Declarations |
  // +--------------+
  | "_declaration_generic_variable"
  | "_declaration_common_variable"
  | "_declaration_common_constant"
  | "declaration_variable"
  | "declaration_constant"
  | "_declaration"



/**
 * NaosRulesContext is the context that every rule should be typed with, this
 * will handle autocomplitions from the ts lsp.
 *
 * NOTE: this is just a GrammarSymbols typed with NaosTreeSitterRules.
 */
export type NaosRulesContext = GrammarSymbols<NaosTreeSitterRules>

/**
 * NaosRuleGroup is the type that allows a collection of rules to implement
 * a partial part of the rules inside NaosTreeSitterRules.
 */
export type NaosRuleGroup = Record<string, RuleBuilder<NaosTreeSitterRules>>;
