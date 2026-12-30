package csfixer

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/token"
)

const (
	setAuto                   = "@auto"
	setAutoRisky              = "@auto:risky"
	setAutoPHPMigration       = "@autoPHPMigration"
	setAutoPHPMigrationRisky  = "@autoPHPMigration:risky"
	setAutoPHPUnitMigration   = "@autoPHPUnitMigration:risky"
	setPERCS                  = "@PER-CS"
	setPERCSRisky             = "@PER-CS:risky"
	migrationsOfPHP           = "@PHP"
	migrationsOfPHPUnit       = "@PHPUnit"
	migrationEnd              = "Migration"
	migrationEndRisky         = "Migration:risky"
	migrationVersionSeparator = "x"
	manifestConfig            = "config"
	manifestPlatform          = "platform"
	manifestRequire           = "require"
	manifestRequireDev        = "require-dev"
	packagePHPUnit            = "phpunit/phpunit"
	packagesPHP               = "php php-64bit php-ipv6 php-zts php-debug"
	constraintOr              = "|"
	constraintOperators       = "v^~>= "
	constraintEnds            = " ,-"
	constraintAnyPart         = ".*"
	msgNoManifest             = "the set goes by a composer.json, and there is none"
	msgNoMigration            = "composer.json has no version that a migration set is for"
	errConstraint             = "%w: %s"
	errManifest               = composer.ManifestName + ": %w"
	msgConstraint             = "a constraint without a version"
)

var (
	// ErrNoManifest is given for a set such as @auto without a composer.json.
	ErrNoManifest = errors.New(msgNoManifest)
	// ErrNoMigration is given for a set of migrations when composer.json does not tell which.
	ErrNoMigration = errors.New(msgNoMigration)
	// ErrConstraint is given for a composer.json with a version that cannot be read.
	ErrConstraint = errors.New(msgConstraint)
)

// automatic are the sets that are others together, as far as composer.json tells which.
var automatic = map[string][]string{
	setAuto:      {setPERCS, setAutoPHPMigration},
	setAutoRisky: {setPERCSRisky, setAutoPHPMigrationRisky, setAutoPHPUnitMigration},
}

// migration is the set for the lowest version that a project takes of one of the packages.
type migration struct {
	start, end string
	packages   []string
}

var migrations = map[string]migration{
	setAutoPHPMigration:      {migrationsOfPHP, migrationEnd, strings.Fields(packagesPHP)},
	setAutoPHPMigrationRisky: {migrationsOfPHP, migrationEndRisky, strings.Fields(packagesPHP)},
	setAutoPHPUnitMigration:  {migrationsOfPHPUnit, migrationEndRisky, []string{packagePHPUnit}},
}

type lowestVersion struct{ major, minor int }

func (v lowestVersion) compare(w lowestVersion) int {
	return cmp.Or(cmp.Compare(v.major, w.major), cmp.Compare(v.minor, w.minor))
}

// set gives the name of the newest set that is not for a newer version than the project takes.
func (m migration) set(manifest []byte) (string, error) {
	lowest, err := m.lowest(manifest)
	if err != nil {
		return token.TextNone, err
	}
	var best string
	var newest lowestVersion
	for name := range ruleSets() {
		v, ok := m.versionOf(name)
		if ok && v.compare(lowest) <= 0 && (best == token.TextNone || v.compare(newest) > 0) {
			best, newest = name, v
		}
	}
	if best == token.TextNone {
		return token.TextNone, ErrNoMigration
	}
	return best, nil
}

func (m migration) versionOf(set string) (lowestVersion, bool) {
	text, starts := strings.CutPrefix(set, m.start)
	text, ends := strings.CutSuffix(text, m.end)
	major, minor, split := strings.Cut(text, migrationVersionSeparator)
	if !starts || !ends || !split {
		return lowestVersion{}, false
	}
	a, errMajor := strconv.Atoi(major)
	b, errMinor := strconv.Atoi(minor)
	return lowestVersion{a, b}, errMajor == nil && errMinor == nil
}

func (m migration) lowest(manifest []byte) (lowestVersion, error) {
	if manifest == nil {
		return lowestVersion{}, ErrNoManifest
	}
	var document any
	if err := json.Unmarshal(manifest, &document); err != nil {
		return lowestVersion{}, fmt.Errorf(errManifest, err)
	}
	tree, isObject := document.(map[string]any)
	if _, isList := document.([]any); !isObject && !isList {
		return lowestVersion{}, fmt.Errorf(errManifest, errNoObject)
	}
	config, _ := tree[manifestConfig].(map[string]any)
	places := []any{tree[manifestRequire], tree[manifestRequireDev]}
	if m.start == migrationsOfPHP {
		places = append(places, config[manifestPlatform])
	}
	var constraints []string
	for _, place := range places {
		packages, _ := place.(map[string]any)
		for _, name := range m.packages {
			if constraint, ok := packages[name].(string); ok {
				constraints = append(constraints, constraint)
			}
		}
	}
	return lowestIn(strings.Join(constraints, constraintOr))
}

// lowestIn gives the lowest version of a constraint with alternatives.
func lowestIn(constraint string) (lowestVersion, error) {
	if constraint == token.TextNone {
		return lowestVersion{}, ErrNoMigration
	}
	var versions []lowestVersion
	for part := range strings.SplitSeq(strings.ReplaceAll(constraint, constraintOr+constraintOr, constraintOr), constraintOr) {
		v, err := versionIn(part)
		if err != nil {
			return lowestVersion{}, err
		}
		versions = append(versions, v)
	}
	return slices.MinFunc(versions, lowestVersion.compare), nil
}

// versionIn reads the first version of a constraint as PHP CS Fixer does, for which <9 has none.
func versionIn(constraint string) (lowestVersion, error) {
	text := strings.TrimLeft(strings.TrimSpace(constraint), constraintOperators)
	if end := strings.IndexAny(text, constraintEnds); end >= 0 {
		text = text[:end]
	}
	text = strings.TrimSuffix(text, constraintAnyPart)
	if text == token.TextNone {
		return lowestVersion{}, fmt.Errorf(errConstraint, ErrConstraint, constraint)
	}
	if !token.IsDigit(text[0]) {
		return lowestVersion{}, ErrNoMigration
	}
	if !composer.IsVersion(text) {
		return lowestVersion{}, fmt.Errorf(errConstraint, ErrConstraint, constraint)
	}
	var numbers [2]int
	parts := strings.Split(text, token.VersionSeparator)
	for i := range min(len(numbers), len(parts)) {
		numbers[i] = leadingNumber(parts[i])
	}
	return lowestVersion{numbers[0], numbers[1]}, nil
}
