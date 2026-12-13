/**
 * separated_by returns a rule that handles the repetition of the given
 * rule by the given separator.
 *
 * NOTE: if canTrail is true the separator can be put event at the end of the sequence.
 */
export function separated_by(rule: Rule, sep: string, canTrail: boolean): Rule {
  return seq(
    rule,
    repeat(seq(
      sep,
      rule
    )),
    ...(canTrail ? [optional(sep)] : [])
  )
}
