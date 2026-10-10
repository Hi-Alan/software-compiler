package scc

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

// The exact-decimal path (S3-0 §12, 00-decisions §12): a declared
// decimal / money / quantity is stored as a scaled INTEGER, never as a REAL
// and never through a float64. Rounding is the declared mode's, applied to
// the exact rational value — a value that came in as text stays exact all the
// way to the stored integer.
//
// The arithmetic below is deliberately rational: big.Rat holds the submitted
// value without a rounding step of its own, so the only rounding that happens
// is the declared mode's, at the very end.

// maxSafeFloat is 2^53: the largest integer a float64 represents exactly. A
// JSON number above it has already lost information before it reached this
// process, so an exact decimal beyond it must be submitted as a string.
const maxSafeFloat = 9007199254740992

// Narrow converts a submitted decimal to the stored scaled integer.
//
// factor is 10^Scale (the lowering's declared narrowing factor); rounding is
// the target's declared mode. The input may be a string (exact, preferred) or
// a JSON number.
func Narrow(value any, factor int64, rounding string, field string) (int64, error) {
	if factor <= 0 {
		return 0, fmt.Errorf("field %s: scale factor must be positive, got %d", field, factor)
	}
	text, err := decimalText(value, factor, field)
	if err != nil {
		return 0, err
	}
	rat, ok := new(big.Rat).SetString(strings.TrimSpace(text))
	if !ok {
		return 0, fmt.Errorf("field %s: %q is not a decimal", field, text)
	}
	rat.Mul(rat, new(big.Rat).SetInt64(factor))
	num, den := rat.Num(), rat.Denom()
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	rounded, err := applyRounding(quo, rem, den, rounding, field)
	if err != nil {
		return 0, err
	}
	if !rounded.IsInt64() {
		return 0, fmt.Errorf("field %s: numeric input exceeds int64 storage", field)
	}
	return rounded.Int64(), nil
}

// decimalText renders the submitted value as decimal text without passing it
// through a float.
func decimalText(value any, factor int64, field string) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case fmt.Stringer:
		// encoding/json's UseNumber path: the submitted text verbatim.
		return v.String(), nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("field %s: numeric input is not finite", field)
		}
		if math.Abs(v)*float64(factor) > maxSafeFloat {
			return "", fmt.Errorf("field %s: submit large exact decimals as strings", field)
		}
		return strconvFormatFloat(v), nil
	case int:
		return fmt.Sprintf("%d", v), nil
	case int64:
		return fmt.Sprintf("%d", v), nil
	default:
		return "", fmt.Errorf("field %s: numeric input must be a decimal string or number", field)
	}
}

// strconvFormatFloat prints a float without an exponent, so "1e3" narrows as
// 1000 rather than tripping the decimal parser.
func strconvFormatFloat(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.12f", v), "0"), ".")
}

// applyRounding applies the declared rounding mode to a truncated quotient.
// rem carries the dividend's sign (the denominator is always positive), so
// "away from zero" and "half up" are one rule rather than two.
func applyRounding(quo, rem, den *big.Int, mode, field string) (*big.Int, error) {
	if rem.Sign() == 0 {
		return quo, nil
	}
	// twice := 2 * |rem|, compared against the denominator: above half,
	// exactly half, or below half.
	twice := new(big.Int).Abs(rem)
	twice.Lsh(twice, 1)
	half := twice.Cmp(den)
	sign := numSign(quo, rem)
	switch mode {
	case "toward_zero":
		return quo, nil
	case "away_from_zero":
		return new(big.Int).Add(quo, big.NewInt(sign)), nil
	case "floor":
		if rem.Sign() < 0 {
			return new(big.Int).Add(quo, big.NewInt(-1)), nil
		}
		return quo, nil
	case "ceiling":
		if rem.Sign() > 0 {
			return new(big.Int).Add(quo, big.NewInt(1)), nil
		}
		return quo, nil
	case "half_up":
		if half >= 0 {
			return new(big.Int).Add(quo, big.NewInt(sign)), nil
		}
		return quo, nil
	case "half_down":
		if half > 0 {
			return new(big.Int).Add(quo, big.NewInt(sign)), nil
		}
		return quo, nil
	case "half_even":
		if half > 0 || (half == 0 && quo.Bit(0) == 1) {
			return new(big.Int).Add(quo, big.NewInt(sign)), nil
		}
		return quo, nil
	default:
		return nil, fmt.Errorf("field %s: rounding mode %q is outside the known set", field, mode)
	}
}

// numSign is the value's sign: a truncated quotient of zero still carries the
// remainder's (0.4 of -0.4 rounds away from zero to -1, not to 1).
func numSign(quo, rem *big.Int) int64 {
	if quo.Sign() != 0 {
		return int64(quo.Sign())
	}
	return int64(rem.Sign())
}

// FormatScaled renders a stored scaled integer as its decimal text: the
// response contract of a declared decimal / money / quantity. It is the exact
// inverse of Narrow — no float, no precision loss on the way out either.
func FormatScaled(value int64, scale int) string {
	if scale <= 0 {
		return fmt.Sprintf("%d", value)
	}
	neg := value < 0
	digits := fmt.Sprintf("%d", value)
	if neg {
		digits = digits[1:]
	}
	for len(digits) <= scale {
		digits = "0" + digits
	}
	whole := digits[:len(digits)-scale]
	fraction := digits[len(digits)-scale:]
	sign := ""
	if neg {
		sign = "-"
	}
	return sign + whole + "." + fraction
}
