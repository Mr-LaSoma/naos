export function separatedBy(rule, sep, canTrail) {
    return seq(
        rule,
        repeat(seq(
            sep,
            rule
        )),
        ...(canTrail ?
            [optional(separator)] :
            []
        )
    )
}