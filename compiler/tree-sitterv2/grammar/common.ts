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
    | "literal_identifier"
    | "_literal"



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
export type NaosRuleGroup = Partial<RuleBuilders<NaosTreeSitterRules, never>>;
