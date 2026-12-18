// Copyright 2026 Always August, LLC
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package schemacheck

import "encoding/json"

// numberClass is the class of a JSON number for the checker: its sign, whether it is zero, whether it is an integer,
// and whether its magnitude is below 1. The numeric keywords of the schema are type and minimum with the values 0 and
// 1, so two numbers of one class give the same result for each of them [design decision 8].
type numberClass struct {
	negative bool
	zero     bool
	integer  bool
	belowOne bool // the magnitude is below 1, and the number is not zero
}

// exponentCap limits the value that the exponent of a number text takes. A larger exponent has the same effect on the
// class as the cap, because the digits of the mantissa are fewer than the cap.
const exponentCap = int64(1) << 60

// classOf finds the class of the number text s, in one pass over its digits. The text must be a number of the JSON
// grammar. The pass needs no number type and no big number, so the cost grows with the length of the text only.
func classOf(s string) numberClass {
	i := 0
	var c numberClass
	if i < len(s) && s[i] == '-' {
		c.negative = true
		i++
	}
	// The mantissa: the digits before and after the point, without the leading zeros of the whole.
	var (
		nd       int64 // the number of mantissa digits after the leading zeros
		trailing int64 // the number of zeros at the end of the mantissa digits
		fracLen  int64 // the number of digits after the point
		nonZero  bool
		afterDot bool
	)
	for ; i < len(s); i++ {
		ch := s[i]
		if ch == '.' {
			afterDot = true
			continue
		}
		if ch < '0' || ch > '9' {
			break
		}
		if afterDot {
			fracLen++
		}
		if ch == '0' {
			if nonZero {
				nd++
				trailing++
			}
			continue
		}
		nonZero = true
		nd++
		trailing = 0
	}
	var exp int64
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNegative := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNegative = s[i] == '-'
			i++
		}
		for ; i < len(s); i++ {
			if exp < exponentCap {
				if exp > (exponentCap-9)/10 {
					exp = exponentCap
				} else {
					exp = exp*10 + int64(s[i]-'0')
				}
			}
		}
		if expNegative {
			exp = -exp
		}
	}
	if !nonZero {
		c.zero = true
		c.integer = true
		return c
	}
	// The value is D * 10^e, where D has nd digits and its last trailing digits are zeros.
	e := exp - fracLen
	c.integer = e >= 0 || trailing >= -e
	c.belowOne = nd+e <= 0
	return c
}

// standIn gives a short number of the same class as the original. The library reads this number, not the original.
func (c numberClass) standIn() json.Number {
	switch {
	case c.zero:
		return "0"
	case c.belowOne && c.negative:
		return "-0.5"
	case c.belowOne:
		return "0.5"
	case c.integer && c.negative:
		return "-1"
	case c.integer:
		return "1"
	case c.negative:
		return "-1.5"
	default:
		return "1.5"
	}
}
