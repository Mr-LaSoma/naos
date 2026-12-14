"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.separated_by = separated_by;
exports.list_of = list_of;
/**
 * separated_by returns a rule that handles the repetition of the given
 * rule by the given separator.
 *
 * NOTE: if canTrail is true the separator can be put event at the end of the sequence.
 */
function separated_by(rule, sep, trailMode) {
    if (trailMode == "must") {
        return repeat1(seq(rule, sep));
    }
    return seq(rule, repeat(seq(sep, rule)), ...(trailMode == "can" ? [optional(sep)] : []));
}
/**
 * list_of returns a rule that handles sequence of a given rule wrapped in a separated_by rule
 *
 * NOTE: see separated_by.
 */
function list_of(lperimeter, rule_name, rule, sep, trailMode, rperimeter) {
    return seq(lperimeter, optional(separated_by(field(rule_name, rule), sep, trailMode)), rperimeter);
}
