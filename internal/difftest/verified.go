package difftest

import (
	"fmt"
	"strconv"

	"github.com/stubbedev/phpkit/analyzer"
)

type Verified struct {
	Run   string
	Path  string
	Line  int
	Code  analyzer.Code
	Repro string
}

const (
	verifiedName   = "verified findings"
	verifiedLayout = "run path line code repro"
	errCode        = "unknown analyzer code %q"
	errListedTwice = "%s:%d %s is listed twice for run %s"
)

func ParseVerified(text string) ([]Verified, error) {
	var verified []Verified
	seen := map[Verified]bool{}
	err := eachLine(text, verifiedName, verifiedLayout, func(fields []string) error {
		line, err := strconv.Atoi(fields[2])
		if err != nil {
			return err
		}
		code, ok := analyzer.ParseCode(fields[3])
		if !ok {
			return fmt.Errorf(errCode, fields[3])
		}
		v := Verified{Run: fields[0], Path: fields[1], Line: line, Code: code, Repro: fields[4]}
		key := Verified{Run: v.Run, Path: v.Path, Line: v.Line, Code: v.Code}
		if seen[key] {
			return fmt.Errorf(errListedTwice, v.Path, v.Line, v.Code, v.Run)
		}
		seen[key] = true
		verified = append(verified, v)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return verified, nil
}

func (v Verified) covers(issue Issue) bool {
	return v.Path == issue.Path && v.Code == issue.Code && issue.Lines.First <= v.Line && v.Line <= issue.Lines.Last
}
