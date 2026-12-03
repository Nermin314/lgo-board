// Package ordering makes position keys that sort between two others, so
// moving a card rewrites one row instead of renumbering a whole column.
//
// It follows the scheme of the fractional-indexing library (David Greenspan's
// "Implementing Fractional Indexing"): a key is a variable-length integer part,
// whose first letter encodes its length, then a base-62 fraction without
// trailing zeros. Appending grows keys logarithmically; inserting between two
// keys extends the fraction. Keys compare byte-wise, as SQLite and PostgreSQL
// ("C" collation) order them.
package ordering

import (
	"errors"
	"strings"
)

const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// smallestInteger is the lowest integer part; keys below it can't be made.
const smallestInteger = "A00000000000000000000000000"

var errInvalid = errors.New("ordering: invalid key")

// ErrOrder means the lower key isn't below the upper one.
var ErrOrder = errors.New("ordering: lower key must sort before upper key")

// Between returns a key that sorts after lo and before hi. An empty lo means
// "before everything", an empty hi "after everything".
func Between(lo, hi string) (string, error) {
	if lo != "" {
		if err := validate(lo); err != nil {
			return "", err
		}
	}
	if hi != "" {
		if err := validate(hi); err != nil {
			return "", err
		}
	}
	if lo != "" && hi != "" && lo >= hi {
		return "", ErrOrder
	}
	switch {
	case lo == "" && hi == "":
		return "a0", nil
	case lo == "":
		ib := integerPart(hi)
		fb := hi[len(ib):]
		if ib == smallestInteger {
			return ib + midpoint("", fb, false), nil
		}
		if ib < hi {
			return ib, nil
		}
		res, ok := decrement(ib)
		if !ok {
			return "", errors.New("ordering: cannot go lower")
		}
		return res, nil
	case hi == "":
		ia := integerPart(lo)
		fa := lo[len(ia):]
		if i, ok := increment(ia); ok {
			return i, nil
		}
		return ia + midpoint(fa, "", true), nil
	}
	ia := integerPart(lo)
	fa := lo[len(ia):]
	ib := integerPart(hi)
	fb := hi[len(ib):]
	if ia == ib {
		return ia + midpoint(fa, fb, false), nil
	}
	if i, ok := increment(ia); ok && i < hi {
		return i, nil
	}

	return ia + midpoint(fa, "", true), nil
}

// After returns a key that sorts after k ("" starts a list).
func After(k string) string {
	key, _ := Between(k, "")
	return key
}

// midpoint returns a fraction between a and b. open means b is unbounded.
func midpoint(a, b string, open bool) string {
	if !open && b != "" {
		n := 0
		for n < len(b) && digitAt(a, n) == b[n] {
			n++
		}
		if n > 0 {
			return b[:n] + midpoint(sliceFrom(a, n), b[n:], false)
		}
	}
	da := 0
	if a != "" {
		da = strings.IndexByte(digits, a[0])
	}
	db := len(digits)
	if !open && b != "" {
		db = strings.IndexByte(digits, b[0])
	}
	if db-da > 1 {
		return string(digits[(da+db+1)/2])
	}
	if !open && len(b) > 1 {
		return b[:1]
	}

	return string(digits[da]) + midpoint(sliceFrom(a, 1), "", true)
}

func digitAt(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return '0'
}

func sliceFrom(s string, i int) string {
	if i < len(s) {
		return s[i:]
	}
	return ""
}

func integerLength(head byte) int {
	switch {
	case head >= 'a' && head <= 'z':
		return int(head-'a') + 2
	case head >= 'A' && head <= 'Z':
		return int('Z'-head) + 2
	}

	return 0
}

func integerPart(k string) string {
	n := integerLength(k[0])
	if n > len(k) {
		return k
	}

	return k[:n]
}

func validate(k string) error {
	if k == smallestInteger {
		return errInvalid
	}
	n := integerLength(k[0])
	if n == 0 || n > len(k) {
		return errInvalid
	}
	for i := 1; i < len(k); i++ {
		if strings.IndexByte(digits, k[i]) < 0 {
			return errInvalid
		}
	}
	if f := k[n:]; strings.HasSuffix(f, "0") {
		return errInvalid
	}

	return nil
}

func increment(x string) (string, bool) {
	head, digs := x[0], []byte(x[1:])
	carry := true
	for i := len(digs) - 1; carry && i >= 0; i-- {
		d := strings.IndexByte(digits, digs[i]) + 1
		if d == len(digits) {
			digs[i] = '0'
		} else {
			digs[i] = digits[d]
			carry = false
		}
	}
	if !carry {
		return string(head) + string(digs), true
	}
	switch head {
	case 'Z':
		return "a0", true
	case 'z':
		return "", false
	}
	h := head + 1
	if h > 'a' {
		digs = append(digs, '0')
	} else {
		digs = digs[:len(digs)-1]
	}

	return string(h) + string(digs), true
}

func decrement(x string) (string, bool) {
	head, digs := x[0], []byte(x[1:])
	borrow := true
	for i := len(digs) - 1; borrow && i >= 0; i-- {
		d := strings.IndexByte(digits, digs[i]) - 1
		if d == -1 {
			digs[i] = digits[len(digits)-1]
		} else {
			digs[i] = digits[d]
			borrow = false
		}
	}
	if !borrow {
		return string(head) + string(digs), true
	}
	switch head {
	case 'a':
		return "Z" + string(digits[len(digits)-1]), true
	case 'A':
		return "", false
	}
	h := head - 1
	if h < 'Z' {
		digs = append(digs, digits[len(digits)-1])
	} else {
		digs = digs[:len(digs)-1]
	}

	return string(h) + string(digs), true
}
