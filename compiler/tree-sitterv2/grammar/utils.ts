import { SYMBOLS } from "./tokens"

type TrailMode = | "must" | "can" | "never";

/**
 * separated_by returns a rule that handles the repetition of the given
 * rule by the given separator.
 *
 * NOTE: if canTrail is true the separator can be put event at the end of the sequence.
 */
export function separated_by(rule: Rule, sep: string, trailMode: TrailMode): Rule {
  if (trailMode == "must") {
    return repeat1(seq(
      rule,
      sep,
    ))
  }

  return seq(
    rule,
    repeat(seq(
      sep,
      rule
    )),
    ...(trailMode == "can" ? [optional(sep)] : [])
  )
}

/**
 * list_of returns a rule that handles sequence of a given rule wrapped in a separated_by rule
 * 
 * NOTE: see separated_by.
 */
export function list_of(lperimeter: string, rule_name: string, rule: Rule, sep: string, trailMode: TrailMode, rperimeter: string): Rule {
  return seq(
    lperimeter,
    optional(separated_by(
      field(rule_name, rule),
      sep,
      trailMode
    )),
    rperimeter,
  )
}
