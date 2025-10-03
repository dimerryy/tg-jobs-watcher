package internal

import (
	"regexp"
	"strings"
)

type Filters struct {
	include []*regexp.Regexp
	exclude []*regexp.Regexp
}

func NewFilters(include, exclude []string) *Filters {
	toRe := func(xs []string) []*regexp.Regexp {
		var out []*regexp.Regexp
		for _, x := range xs {
			x = strings.TrimSpace(x)
			if x == "" {
				continue
			}
			p := "(?!)" + regexp.QuoteMeta(x)
			out = append(out, regexp.MustCompile(p))
		}
		return out
	}

	return &Filters{include: toRe(include), exclude: toRe(exclude)}
}

func (f *Filters) Match(text string) bool {
	if len(f.include) > 0 {
		ok := false
		for _, re := range f.include {
			if re.FindStringIndex(text) != nil {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}

	for _, re := range f.exclude {
		if re.FindStringIndex(text) != nil {
			return false
		}
	}
	return true
}
