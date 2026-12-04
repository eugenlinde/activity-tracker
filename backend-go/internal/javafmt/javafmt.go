package javafmt

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Instant(t time.Time) string {
	u := t.UTC()
	base := u.Format("2006-01-02T15:04:05")
	nanos := u.Nanosecond()
	fraction := ""
	switch {
	case nanos == 0:
	case nanos%1_000_000 == 0:
		fraction = fmt.Sprintf(".%03d", nanos/1_000_000)
	case nanos%1_000 == 0:
		fraction = fmt.Sprintf(".%06d", nanos/1_000)
	default:
		fraction = fmt.Sprintf(".%09d", nanos)
	}
	result := base + fraction + "Z"
	return result
}

func ParseInstant(text string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, err
	}
	result := parsed.UTC()
	return result, nil
}

func Duration(nanosTotal int64) string {
	if nanosTotal == 0 {
		return "PT0S"
	}
	seconds := floorDiv(nanosTotal, 1_000_000_000)
	nanos := nanosTotal - seconds*1_000_000_000
	effective := seconds
	if seconds < 0 && nanos > 0 {
		effective++
	}
	hours := effective / 3600
	minutes := (effective % 3600) / 60
	secs := effective % 60
	var b strings.Builder
	b.WriteString("PT")
	if hours != 0 {
		b.WriteString(strconv.FormatInt(hours, 10) + "H")
	}
	if minutes != 0 {
		b.WriteString(strconv.FormatInt(minutes, 10) + "M")
	}
	if secs == 0 && nanos == 0 && b.Len() > 2 {
		result := b.String()
		return result
	}
	if seconds < 0 && nanos > 0 && secs == 0 {
		b.WriteString("-0")
	} else {
		b.WriteString(strconv.FormatInt(secs, 10))
	}
	if nanos > 0 {
		var digits string
		if seconds < 0 {
			digits = strconv.FormatInt(2*1_000_000_000-nanos, 10)
		} else {
			digits = strconv.FormatInt(nanos+1_000_000_000, 10)
		}
		digits = strings.TrimRight(digits, "0")
		b.WriteString("." + digits[1:])
	}
	b.WriteString("S")
	result := b.String()
	return result
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

var durationPattern = regexp.MustCompile(`(?i)^([-+]?)P(?:([-+]?[0-9]+)D)?(T(?:([-+]?[0-9]+)H)?(?:([-+]?[0-9]+)M)?(?:([-+]?[0-9]+)(?:[.,]([0-9]{0,9}))?S)?)?$`)

var ErrDuration = errors.New("invalid duration")

func ParseDuration(text string) (int64, error) {
	m := durationPattern.FindStringSubmatch(text)
	if m == nil || m[3] == "T" || (m[2] == "" && m[3] == "") {
		return 0, ErrDuration
	}
	total := new(big.Int)
	add := func(part string, unit int64) error {
		if part == "" {
			return nil
		}
		v, ok := new(big.Int).SetString(strings.TrimPrefix(part, "+"), 10)
		if !ok {
			return ErrDuration
		}
		total.Add(total, v.Mul(v, big.NewInt(unit*1_000_000_000)))
		return nil
	}
	if err := add(m[2], 86400); err != nil {
		return 0, err
	}
	if err := add(m[4], 3600); err != nil {
		return 0, err
	}
	if err := add(m[5], 60); err != nil {
		return 0, err
	}
	if err := add(m[6], 1); err != nil {
		return 0, err
	}
	if m[7] != "" {
		frac := m[7] + strings.Repeat("0", 9-len(m[7]))
		n, _ := strconv.ParseInt(frac, 10, 64)
		if strings.HasPrefix(m[6], "-") {
			n = -n
		}
		total.Add(total, big.NewInt(n))
	}
	if m[1] == "-" {
		total.Neg(total)
	}
	if !total.IsInt64() {
		return 0, ErrDuration
	}
	result := total.Int64()
	return result, nil
}

func DurationFromSeconds(text string) (int64, error) {
	d, err := ParseDecimal(text)
	if err != nil {
		return 0, err
	}
	nanos := d.Rescale(9, false)
	if !nanos.unscaled.IsInt64() {
		return 0, ErrDuration
	}
	result := nanos.unscaled.Int64()
	return result, nil
}

func Double(v float64) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "Infinity"
	}
	if math.IsInf(v, -1) {
		return "-Infinity"
	}
	if v == 0 {
		if math.Signbit(v) {
			return "-0.0"
		}
		return "0.0"
	}
	sci := strconv.FormatFloat(v, 'e', -1, 64)
	sign := ""
	if sci[0] == '-' {
		sign = "-"
		sci = sci[1:]
	}
	mantissa, expText, _ := strings.Cut(sci, "e")
	exp, _ := strconv.Atoi(expText)
	digits := strings.Replace(mantissa, ".", "", 1)
	abs := math.Abs(v)
	if abs >= 1e-3 && abs < 1e7 {
		var plain string
		if exp >= 0 {
			if len(digits) <= exp+1 {
				plain = digits + strings.Repeat("0", exp+1-len(digits)) + ".0"
			} else {
				plain = digits[:exp+1] + "." + digits[exp+1:]
			}
		} else {
			plain = "0." + strings.Repeat("0", -exp-1) + digits
		}
		result := sign + plain
		return result
	}
	rest := digits[1:]
	if rest == "" {
		rest = "0"
	}
	result := sign + digits[:1] + "." + rest + "E" + strconv.Itoa(exp)
	return result
}

type Decimal struct {
	unscaled *big.Int
	scale    int
}

var decimalPattern = regexp.MustCompile(`^([+-]?)([0-9]*)(?:\.([0-9]*))?(?:[eE]([+-]?[0-9]+))?$`)

var ErrDecimal = errors.New("invalid decimal")

func ParseDecimal(text string) (Decimal, error) {
	m := decimalPattern.FindStringSubmatch(text)
	if m == nil || (m[2] == "" && m[3] == "") {
		return Decimal{}, ErrDecimal
	}
	digits := m[2] + m[3]
	unscaled, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Decimal{}, ErrDecimal
	}
	if m[1] == "-" {
		unscaled.Neg(unscaled)
	}
	scale := len(m[3])
	if m[4] != "" {
		exp, err := strconv.Atoi(m[4])
		if err != nil {
			return Decimal{}, ErrDecimal
		}
		scale -= exp
	}
	result := Decimal{unscaled: unscaled, scale: scale}
	return result, nil
}

func MustDecimal(text string) Decimal {
	d, err := ParseDecimal(text)
	if err != nil {
		panic(err)
	}
	return d
}

func DecimalFromDouble(v float64) Decimal {
	result := MustDecimal(Double(v))
	return result
}

func DecimalFromInt(v int64) Decimal {
	result := Decimal{unscaled: big.NewInt(v), scale: 0}
	return result
}

func (d Decimal) IsZeroValue() bool {
	return d.unscaled == nil
}

func (d Decimal) Precision() int {
	s := new(big.Int).Abs(d.unscaled).String()
	result := len(s)
	return result
}

func (d Decimal) Scale() int {
	return d.scale
}

func (d Decimal) StripTrailingZeros() Decimal {
	u := new(big.Int).Set(d.unscaled)
	scale := d.scale
	if u.Sign() == 0 {
		result := Decimal{unscaled: u, scale: 0}
		return result
	}
	ten := big.NewInt(10)
	rem := new(big.Int)
	for {
		q, r := new(big.Int).QuoRem(u, ten, rem)
		if r.Sign() != 0 {
			break
		}
		u = q
		scale--
	}
	result := Decimal{unscaled: u, scale: scale}
	return result
}

func (d Decimal) Rescale(scale int, halfUp bool) Decimal {
	if scale >= d.scale {
		factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale-d.scale)), nil)
		result := Decimal{unscaled: new(big.Int).Mul(d.unscaled, factor), scale: scale}
		return result
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d.scale-scale)), nil)
	q, r := new(big.Int).QuoRem(d.unscaled, factor, new(big.Int))
	if halfUp {
		twice := new(big.Int).Mul(new(big.Int).Abs(r), big.NewInt(2))
		if twice.Cmp(factor) >= 0 {
			if d.unscaled.Sign() < 0 {
				q.Sub(q, big.NewInt(1))
			} else {
				q.Add(q, big.NewInt(1))
			}
		}
	}
	result := Decimal{unscaled: q, scale: scale}
	return result
}

func (d Decimal) Cmp(other Decimal) int {
	scale := max(d.scale, other.scale)
	a := d.Rescale(scale, false)
	b := other.Rescale(scale, false)
	result := a.unscaled.Cmp(b.unscaled)
	return result
}

func (d Decimal) HasFraction() bool {
	if d.scale <= 0 {
		return false
	}
	whole := d.Rescale(0, false)
	result := whole.Cmp(d) != 0
	return result
}

func (d Decimal) Int64() (int64, bool) {
	whole := d.Rescale(0, false)
	if !whole.unscaled.IsInt64() {
		return 0, false
	}
	return whole.unscaled.Int64(), true
}

func (d Decimal) Mul(other Decimal) Decimal {
	result := Decimal{unscaled: new(big.Int).Mul(d.unscaled, other.unscaled), scale: d.scale + other.scale}
	return result
}

func (d Decimal) String() string {
	coeff := new(big.Int).Abs(d.unscaled).String()
	sign := ""
	if d.unscaled.Sign() < 0 {
		sign = "-"
	}
	adjusted := -d.scale + len(coeff) - 1
	if d.scale >= 0 && adjusted >= -6 {
		if d.scale == 0 {
			result := sign + coeff
			return result
		}
		if len(coeff) > d.scale {
			point := len(coeff) - d.scale
			result := sign + coeff[:point] + "." + coeff[point:]
			return result
		}
		result := sign + "0." + strings.Repeat("0", d.scale-len(coeff)) + coeff
		return result
	}
	mantissa := coeff[:1]
	if len(coeff) > 1 {
		mantissa += "." + coeff[1:]
	}
	expSign := ""
	if adjusted >= 0 {
		expSign = "+"
	}
	result := sign + mantissa + "E" + expSign + strconv.Itoa(adjusted)
	return result
}

func (d Decimal) PlainString() string {
	if d.scale <= 0 {
		whole := d.Rescale(0, false)
		result := whole.unscaled.String()
		return result
	}
	coeff := new(big.Int).Abs(d.unscaled).String()
	sign := ""
	if d.unscaled.Sign() < 0 {
		sign = "-"
	}
	if len(coeff) <= d.scale {
		coeff = strings.Repeat("0", d.scale-len(coeff)+1) + coeff
	}
	point := len(coeff) - d.scale
	result := sign + coeff[:point] + "." + coeff[point:]
	return result
}

func (d Decimal) MarshalJSON() ([]byte, error) {
	result := []byte(d.String())
	return result, nil
}

type Random struct {
	seed int64
}

const (
	multiplier = 0x5DEECE66D
	addend     = 0xB
	mask       = (int64(1) << 48) - 1
)

func NewRandom(seed int64) *Random {
	result := &Random{seed: (seed ^ multiplier) & mask}
	return result
}

func (r *Random) next(bits uint) int32 {
	r.seed = (r.seed*multiplier + addend) & mask
	result := int32(r.seed >> (48 - bits))
	return result
}

func (r *Random) NextInt(bound int32) int32 {
	v := r.next(31)
	m := bound - 1
	if bound&m == 0 {
		result := int32((int64(bound) * int64(v)) >> 31)
		return result
	}
	u := v
	for {
		v = u % bound
		if u-v+m >= 0 {
			break
		}
		u = r.next(31)
	}
	return v
}

func (r *Random) NextDouble() float64 {
	hi := int64(r.next(26))
	lo := int64(r.next(27))
	result := float64((hi<<27)+lo) * (1.0 / float64(int64(1)<<53))
	return result
}

func Round(v float64) int64 {
	result := int64(math.Floor(v + 0.5))
	return result
}
