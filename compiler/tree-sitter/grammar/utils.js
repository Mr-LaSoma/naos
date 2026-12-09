/**
 * separatedBy returns a rule for a list of `rule` separated by `sep`,
 * optionally allowing a trailing separator.
 */
export function separatedBy(rule, sep, canTrail) {
    return seq(
        rule,
        repeat(seq(
            sep,
            rule
        )),
        ...(canTrail ?
            [optional(sep)] :
            []
        )
    )
}
