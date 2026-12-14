package main

import (
	"fmt"
	"strings"
)

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range 1-3999", n)
	}

	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

	res := ""
	for i := 0; i < len(vals); i++ {
		for n >= vals[i] {
			res += syms[i]
			n -= vals[i]
		}
	}
	return res, nil
}

func symbolVal(ch byte) (int, bool) {
	switch ch {
	case 'I', 'i':
		return 1, true
	case 'V', 'v':
		return 5, true
	case 'X', 'x':
		return 10, true
	case 'L', 'l':
		return 50, true
	case 'C', 'c':
		return 100, true
	case 'D', 'd':
		return 500, true
	case 'M', 'm':
		return 1000, true
	default:
		return 0, false
	}
}

func FromRoman(s string) (int, error) {
	if len(s) == 0 {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	vals := make([]int, len(s))
	for i := 0; i < len(s); i++ {
		v, ok := symbolVal(s[i])
		if !ok {
			return 0, fmt.Errorf("invalid symbol '%c' in %q", s[i], s)
		}
		vals[i] = v
	}

	total := 0
	for i := 0; i < len(vals); i++ {
		if i+1 < len(vals) && vals[i] < vals[i+1] {
			total -= vals[i]
		} else {
			total += vals[i]
		}
	}

	canonical, err := ToRoman(total)
	if err != nil || canonical != strings.ToUpper(s) {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	return total, nil
}

func main() {
	toTests := []int{1994, 2026, 3999, 0, 4000}
	for _, n := range toTests {
		res, err := ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d) error: %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, res)
		}
	}

	fromTests := []string{"MMXXVI", "mcmxciv", "IIII", "IC", "ABC"}
	for _, s := range fromTests {
		res, err := FromRoman(s)
		if err != nil {
			fmt.Printf("FromRoman(%q) error: %v\n", s, err)
		} else {
			fmt.Printf("FromRoman(%q) = %d\n", s, res)
		}
	}

	ok := true
	for n := 1; n <= 3999; n++ {
		r, err := ToRoman(n)
		if err != nil {
			ok = false
			break
		}
		back, err := FromRoman(r)
		if err != nil || back != n {
			ok = false
			break
		}
	}
	if ok {
		fmt.Println("round trip 1..3999: OK")
	} else {
		fmt.Println("round trip 1..3999: FAIL")
	}
}
