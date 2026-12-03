package web

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"activitytracker/internal/javafmt"
)

const (
	MsgNotNull       = "must not be null"
	MsgNotBlank      = "must not be blank"
	MsgEmail         = "must be a well-formed email address"
	MsgPastOrPresent = "must be a date in the past or in the present"
)

type Violations map[string][]string

func (v Violations) Add(field, message string) {
	v[field] = append(v[field], message)
}

func (v Violations) Err() error {
	if len(v) == 0 {
		return nil
	}
	return Invalid(v)
}

func SizeMessage(min, max int) string {
	result := "size must be between " + strconv.Itoa(min) + " and " + strconv.Itoa(max)
	return result
}

func MinMessage(min int64) string {
	result := "must be greater than or equal to " + strconv.FormatInt(min, 10)
	return result
}

func MaxMessage(max int64) string {
	result := "must be less than or equal to " + strconv.FormatInt(max, 10)
	return result
}

func DigitsMessage(integer, fraction int) string {
	result := "numeric value out of bounds (<" + strconv.Itoa(integer) + " digits>.<" + strconv.Itoa(fraction) + " digits> expected)"
	return result
}

func Length(s string) int {
	result := len(utf16.Encode([]rune(s)))
	return result
}

func Blank(s string) bool {
	result := strings.TrimFunc(s, func(r rune) bool { return r <= ' ' }) == ""
	return result
}

func CheckSize(v Violations, field string, s *string, min, max int) {
	if s == nil {
		return
	}
	n := Length(*s)
	if n < min || n > max {
		v.Add(field, SizeMessage(min, max))
	}
}

type DecimalRule struct {
	Min, Max          string
	Integer, Fraction int
}

func CheckDecimal(v Violations, field string, d *javafmt.Decimal, rule DecimalRule) {
	if d == nil {
		v.Add(field, MsgNotNull)
		return
	}
	if d.Cmp(javafmt.MustDecimal(rule.Min)) < 0 {
		v.Add(field, "must be greater than or equal to "+rule.Min)
	}
	if d.Cmp(javafmt.MustDecimal(rule.Max)) > 0 {
		v.Add(field, "must be less than or equal to "+rule.Max)
	}
	stripped := d.StripTrailingZeros()
	integerPart := stripped.Precision() - stripped.Scale()
	fractionPart := max(stripped.Scale(), 0)
	if integerPart > rule.Integer || fractionPart > rule.Fraction {
		v.Add(field, DigitsMessage(rule.Integer, rule.Fraction))
	}
}

func CheckPastOrPresent(v Violations, field string, t *time.Time, now time.Time) {
	if t != nil && t.After(now) {
		v.Add(field, MsgPastOrPresent)
	}
}

const atom = "[a-z0-9!#$%&'*+/=?^_`{|}~\u0080-￿-]"

var (
	localPart  = regexp.MustCompile(`(?i)^(?:` + atom + `+|"(?:[a-z0-9!#$%&'*.(),<>\[\]:;  @+/=?^_` + "`" + `{|}~\x{0080}-\x{FFFF}-]|\\\\|\\")*")(?:\.(?:` + atom + `+|"(?:[a-z0-9!#$%&'*.(),<>\[\]:;  @+/=?^_` + "`" + `{|}~\x{0080}-\x{FFFF}-]|\\\\|\\")*"))*$`)
	domainName = regexp.MustCompile(`(?i)^[a-z\x{0080}-\x{FFFF}0-9!#$%&'*+/=?^_` + "`" + `{|}~]+(?:-+[a-z\x{0080}-\x{FFFF}0-9!#$%&'*+/=?^_` + "`" + `{|}~]+)*(?:\.[a-z\x{0080}-\x{FFFF}0-9!#$%&'*+/=?^_` + "`" + `{|}~]+(?:-+[a-z\x{0080}-\x{FFFF}0-9!#$%&'*+/=?^_` + "`" + `{|}~]+)*)*$`)
	ipLiteral  = regexp.MustCompile(`^\[(?:[0-9]{1,3}\.){3}[0-9]{1,3}\]$|^\[IPv6:[0-9a-fA-F:.]+\]$`)
)

func ValidEmail(email string) bool {
	if email == "" {
		return true
	}
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return false
	}
	local := email[:at]
	domain := email[at+1:]
	if Length(local) > 64 || !localPart.MatchString(local) {
		return false
	}
	if domain == "" || Length(domain) > 255 {
		return false
	}
	if strings.HasPrefix(domain, "[") {
		result := ipLiteral.MatchString(domain)
		return result
	}
	if strings.HasSuffix(domain, ".") {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if Length(label) > 63 {
			return false
		}
	}
	result := domainName.MatchString(domain)
	return result
}

func NormalizeEmail(email *string) *string {
	if email == nil {
		return nil
	}
	result := strings.ToLower(strings.TrimFunc(*email, isJavaWhitespace))
	return &result
}

func isJavaWhitespace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x1c, 0x1d, 0x1e, 0x1f, 0x85, 0x1680, 0x2028, 0x2029, 0x205f, 0x3000:
		return true
	}
	return (r >= 0x2000 && r <= 0x2006) || (r >= 0x2008 && r <= 0x200a)
}

func CheckEmail(v Violations, field string, email *string) {
	if email == nil {
		v.Add(field, MsgNotNull)
		v.Add(field, MsgNotBlank)
		return
	}
	if Blank(*email) {
		v.Add(field, MsgNotBlank)
	}
	if !ValidEmail(*email) {
		v.Add(field, MsgEmail)
	}
}
