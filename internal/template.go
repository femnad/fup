package internal

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"text/template"
)

var UtilFns = template.FuncMap{
	"cut":     cut,
	"head":    head,
	"tail":    tail,
	"iter":    iterItems,
	"iterMap": iterMap,
	"prepend": prepend,
	"revCut":  reverseCut,
	"split":   split,
	"splitBy": splitBy,
}

type keyValue struct {
	key   string
	value string
}

func absIndex(s string, i int) (int, error) {
	sLen := len(s)
	if i < 0 {
		i = sLen + i
	}
	if i < 0 || i >= sLen {
		return 0, fmt.Errorf("invalid index %d for string %s", i, s)
	}

	return i, nil
}

func cut(i int, s string) (string, error) {
	i, err := absIndex(s, i)
	if err != nil {
		return "", err
	}

	return s[i:], nil
}

func head(i int, s string) (string, error) {
	return splitBy("\n", i, s)
}

func tail(i int, s string) (string, error) {
	if i < 0 {
		headIdx := math.Abs(float64(i))
		return head(int(headIdx)-1, s)
	}
	lines := strings.Split(s, "\n")
	numLines := len(lines)
	if i > numLines-1 {
		return "", fmt.Errorf("invalid tail index %d for %s", i, s)
	}

	fwdIdx := numLines - 1 - i
	return lines[fwdIdx], nil
}

func iterItems(items ...string) []string {
	return items
}

func iterMap(items ...string) (map[string]string, error) {
	numItems := len(items)
	if numItems%2 != 0 {
		return nil, fmt.Errorf("need an even number of items for building a map")
	}

	mapping := make(map[string]string)
	var pair *keyValue
	for index, item := range items {
		if index%2 == 0 {
			if pair != nil {
				mapping[pair.key] = pair.value
			}
			pair = &keyValue{key: item}
		} else {
			pair.value = item
		}
		if index == numItems-1 {
			mapping[pair.key] = pair.value
		}
	}

	return mapping, nil
}

func prepend(base, prefix string) (string, error) {
	return fmt.Sprintf("%s%s", prefix, base), nil
}

func reverseCut(i int, s string) (string, error) {
	i, err := absIndex(s, i)
	if err != nil {
		return "", err
	}

	return s[:i], nil
}

func split(i int, s string) (string, error) {
	return splitBy(" ", i, s)
}

func splitBy(delimiter string, i int, s string) (string, error) {
	s = strings.Trim(s, delimiter)
	fields := strings.Split(s, delimiter)
	numFields := len(fields)
	if i < 0 {
		i = numFields + i
	}
	if i >= numFields {
		return "", fmt.Errorf("input %s has not have field with index %d when split by %s", s, i, delimiter)
	}
	return fields[i], nil
}

func RunTemplateFn(input, tmplFn string) (string, error) {
	tmpl := template.New("post-proc").Funcs(UtilFns)

	ctx := struct {
		Args string
	}{Args: input}

	tmplTxt := fmt.Sprintf("{{ print .Args | %s }}", tmplFn)
	parsed, err := tmpl.Parse(tmplTxt)
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	err = parsed.Execute(&out, ctx)
	if err != nil {
		Logger.Error().Err(err).Str("fn", tmplFn).Str("input", input).Msg("Error executing template function")
		return "", err
	}

	return out.String(), nil
}
