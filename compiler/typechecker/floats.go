package typechecker

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/Mr-LaSoma/naos-scuola/diag"
)

// floatLimits describes what a float type can hold.
type floatLimits struct {
	// max is the largest finite value.
	max *big.Float
	// minSubnormal is the smallest positive value: anything nonzero
	// below half of it would silently become 0.
	minSubnormal *big.Float
	// maxDigits is the number of significant decimal digits needed to
	// round-trip the type. A literal with more digits than this can't
	// be represented without losing precision.
	maxDigits int
}

// Go has no float16, so the f16 limits are written by hand (IEEE 754 binary16).
var floatLimitsByType = map[*Basic]floatLimits{
	F16: {
		max:          big.NewFloat(65504),
		minSubnormal: new(big.Float).SetMantExp(big.NewFloat(1), -24),
		maxDigits:    5,
	},
	F32: {
		max:          big.NewFloat(math.MaxFloat32),
		minSubnormal: big.NewFloat(math.SmallestNonzeroFloat32),
		maxDigits:    9,
	},
	F64: {
		max:          big.NewFloat(math.MaxFloat64),
		minSubnormal: big.NewFloat(math.SmallestNonzeroFloat64),
		maxDigits:    17,
	},
}

// maxDecimalOrder is a fast reject: no float type reaches 10^400 or
// goes below 10^-400, so we never build huge big.Floats for literals
// like 1e-1453647.
const maxDecimalOrder = 400

// parseDecimal splits a decimal literal ("-12.50e+3") into its
// significant digits (no leading / trailing zeros) and the position of
// the decimal point, so that: value = 0.DIGITS * 10^pointPos.
// digits is "" when the value is zero.
func parseDecimal(text string) (digits string, pointPos int) {
	s := strings.TrimLeft(text, "+-")

	mant, expStr := s, ""
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mant, expStr = s[:i], s[i+1:]
	}

	intPart, fracPart := mant, ""
	if i := strings.IndexByte(mant, '.'); i >= 0 {
		intPart, fracPart = mant[:i], mant[i+1:]
	}

	const clamp = 1 << 30
	exp := 0
	if expStr != "" {
		n, err := strconv.Atoi(expStr)
		switch {
		case err == nil && n > clamp:
			exp = clamp
		case err == nil && n < -clamp:
			exp = -clamp
		case err == nil:
			exp = n
		case strings.HasPrefix(expStr, "-"): // out of the int range
			exp = -clamp
		default:
			exp = clamp
		}
	}

	all := intPart + fracPart
	pointPos = len(intPart) + exp

	trimmed := strings.TrimLeft(all, "0")
	pointPos -= len(all) - len(trimmed)
	trimmed = strings.TrimRight(trimmed, "0")

	return trimmed, pointPos
}

// checkFloatFits checks that the decimal literal text can be stored in
// the float type t. It reports an error and returns false if:
//
//   - the value is bigger than the maximum of the type (overflow)
//   - the value is nonzero but so small that it would become 0 (underflow)
//   - the literal has more significant digits than the type can keep
//
// text can be a float literal or an integer literal (`var x: f32 = 5;`).
func (c *Checker) checkFloatFits(span diag.Span, text string, t *Basic) bool {
	lim, ok := floatLimitsByType[t]
	if !ok {
		c.internalf(span, "no float limits for type %s", t)
		return false
	}

	digits, pointPos := parseDecimal(text)
	if digits == "" {
		return true // zero fits everywhere
	}

	if pointPos > maxDecimalOrder {
		c.errorf(span, "literal %s is out of range for type %s (max %s)",
			text, t, lim.max.Text('g', 10))
		return false
	}
	if pointPos < -maxDecimalOrder {
		c.errorf(span, "literal %s is too small for type %s (it would become 0)", text, t)
		return false
	}

	// value = digits * 10^(pointPos - len(digits))
	v, _, err := big.ParseFloat(
		digits+"e"+strconv.Itoa(pointPos-len(digits)),
		10, 256, big.ToNearestEven,
	)
	if err != nil {
		c.internalf(span, "invalid float literal %q: %v", text, err)
		return false
	}

	if v.Cmp(lim.max) > 0 {
		c.errorf(span, "literal %s is out of range for type %s (max %s)",
			text, t, lim.max.Text('g', 10))
		return false
	}

	half := new(big.Float).Quo(lim.minSubnormal, big.NewFloat(2))
	if v.Cmp(half) < 0 {
		c.errorf(span, "literal %s is too small for type %s (it would become 0)", text, t)
		return false
	}

	if len(digits) > lim.maxDigits {
		c.errorf(span,
			"literal %s has %d significant digits, but %s keeps at most %d (precision would be lost)",
			text, len(digits), t, lim.maxDigits)
		return false
	}

	return true
}