package csfixer

import "strings"

// rewrite makes a text out of another one, part by part, and copies nothing for as long as the parts
// are those of the other text.
type rewrite struct {
	src     string
	same    int
	differs bool
	out     strings.Builder
}

func (r *rewrite) put(part string) {
	if !r.differs {
		if strings.HasPrefix(r.src[r.same:], part) {
			r.same += len(part)
			return
		}
		r.differs = true
		r.out.Grow(len(r.src))
		r.out.WriteString(r.src[:r.same])
	}
	r.out.WriteString(part)
}

func (r *rewrite) text() string {
	if r.differs {
		return r.out.String()
	}
	return r.src[:r.same]
}
