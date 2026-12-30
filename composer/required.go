package composer

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	keyPlatform         = "platform"
	phpPackages         = "php php-64bit php-ipv6 php-zts php-debug"
	alternatives        = "|"
	alternativesDoubled = alternatives + alternatives
	constraintOperators = "v^~>= "
	constraintEnds      = " ,-"
	constraintAnyPart   = ".*"
)

var phpPackageNames = strings.Fields(phpPackages)

// Release is a version without what comes behind its first two numbers.
type Release struct{ Major, Minor int }

func (r Release) Compare(s Release) int {
	return cmp.Or(cmp.Compare(r.Major, s.Major), cmp.Compare(r.Minor, s.Minor))
}

func (r Release) String() string {
	return strconv.Itoa(r.Major) + token.VersionSeparator + strconv.Itoa(r.Minor)
}

// Requirements are the constraints that a composer.json has for some packages, and the versions
// that it has Composer take for those of the machine.
type Requirements struct{ Required, Platform []string }

// Requires reads what a composer.json says of packages.
func Requires(manifest []byte, packages ...string) (Requirements, error) {
	var document any
	if err := json.Unmarshal(manifest, &document); err != nil {
		return Requirements{}, fmt.Errorf(errDecoding, ManifestName, err)
	}
	tree, isObject := document.(map[string]any)
	if _, isList := document.([]any); !isObject && !isList {
		return Requirements{}, fmt.Errorf(errInFile, ManifestName, ErrFormat)
	}
	constraints := func(places ...any) (found []string) {
		for _, place := range places {
			stated, _ := place.(map[string]any)
			for _, name := range packages {
				if constraint, ok := stated[name].(string); ok {
					found = append(found, constraint)
				}
			}
		}
		return found
	}
	config, _ := tree[configSection].(map[string]any)
	return Requirements{constraints(tree[linkRequire], tree[linkRequireDev]), constraints(config[keyPlatform])}, nil
}

// RequiresPHP is Requires for PHP, under any of the names that Composer has for it.
func RequiresPHP(manifest []byte) (Requirements, error) {
	return Requires(manifest, phpPackageNames...)
}

// PHPVersion gives the version of PHP that a project is for: the one that its composer.json has
// Composer install for, and else the lowest that it requires. The error is ErrNoRelease when it
// tells neither.
func PHPVersion(manifest []byte) (token.Version, error) {
	of, err := RequiresPHP(manifest)
	if err != nil {
		return token.Latest, err
	}
	constraints := of.Platform
	if len(constraints) == 0 {
		constraints = of.Required
	}
	lowest, err := Lowest(constraints)
	if err != nil {
		return token.Latest, err
	}
	return token.ParseVersion(lowest.String())
}

// Lowest gives the lowest release that any of the constraints begins with. The error is
// ErrNoRelease where none has one, as an upper bound and * do not.
func Lowest(constraints []string) (Release, error) {
	constraint := strings.Join(constraints, alternatives)
	if constraint == token.TextNone {
		return Release{}, ErrNoRelease
	}
	var releases []Release
	for part := range strings.SplitSeq(strings.ReplaceAll(constraint, alternativesDoubled, alternatives), alternatives) {
		r, err := releaseIn(part)
		if err != nil {
			return Release{}, err
		}
		releases = append(releases, r)
	}
	return slices.MinFunc(releases, Release.Compare), nil
}

// releaseIn reads the first version of a constraint as PHP CS Fixer does, for which <9 has none.
func releaseIn(constraint string) (Release, error) {
	text := strings.TrimLeft(strings.TrimSpace(constraint), constraintOperators)
	if end := strings.IndexAny(text, constraintEnds); end >= 0 {
		text = text[:end]
	}
	text = strings.TrimSuffix(text, constraintAnyPart)
	if text == token.TextNone {
		return Release{}, fmt.Errorf(errNoVersionIn, ErrConstraint, constraint)
	}
	if !token.IsDigit(text[0]) {
		return Release{}, ErrNoRelease
	}
	if !IsVersion(text) {
		return Release{}, fmt.Errorf(errNoVersionIn, ErrConstraint, constraint)
	}
	major, rest, _ := strings.Cut(text, token.VersionSeparator)
	minor, _, _ := strings.Cut(rest, token.VersionSeparator)
	return Release{token.LeadingInt(major), token.LeadingInt(minor)}, nil
}
