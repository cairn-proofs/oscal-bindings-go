package gen

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// GoName returns the Go name of a property key or an enum value, as [GEN-011] defines. A word is a sequence of ASCII
// letters and digits. The first letter of a word is in upper case and the other letters are in lower case.
func GoName(s string) (string, error) {
	var b strings.Builder
	inWord := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
			if !inWord {
				c -= 'a' - 'A'
			}
			b.WriteByte(c)
			inWord = true
		case c >= 'A' && c <= 'Z':
			if inWord {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
			inWord = true
		case c >= '0' && c <= '9':
			b.WriteByte(c)
			inWord = true
		default:
			inWord = false
		}
	}
	if b.Len() == 0 {
		return "", fmt.Errorf("%q has no letter or digit, so it has no Go name", s)
	}
	return b.String(), nil
}

// fieldName returns the Go name of a property key. The name of a field must start with a letter.
func fieldName(key string) (string, error) {
	name, err := GoName(key)
	if err != nil {
		return "", err
	}
	if name[0] >= '0' && name[0] <= '9' {
		return "", fmt.Errorf("the Go name %s of %q starts with a digit", name, key)
	}
	return name, nil
}

// Const is one constant of an enum type.
type Const struct {
	Name  string
	Value string
}

// enumConstants returns the constants of the enum type typeName. It reports each empty name and each pair of values
// with one Go name.
func enumConstants(typeName string, values []string) ([]Const, error) {
	var problems []error
	byName := map[string]string{}
	var consts []Const
	for _, v := range values {
		goName, err := GoName(v)
		if err != nil {
			problems = append(problems, fmt.Errorf("enum %s: %w", typeName, err))
			continue
		}
		name := typeName + goName
		if prev, dup := byName[name]; dup {
			problems = append(problems, fmt.Errorf("enum %s: the values %q and %q have the same Go name %s",
				typeName, prev, v, name))
			continue
		}
		byName[name] = v
		consts = append(consts, Const{Name: name, Value: v})
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return consts, nil
}

// checkUnique reports each exported name that more than one declaration uses. The argument maps a name to the
// descriptions of its declarations.
func checkUnique(declared map[string][]string) error {
	var names []string
	for name, uses := range declared {
		if len(uses) > 1 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var problems []error
	for _, name := range names {
		problems = append(problems, fmt.Errorf("the exported name %s has more than one declaration: %s",
			name, strings.Join(declared[name], ", ")))
	}
	return errors.Join(problems...)
}
