package csfixer

import (
	"errors"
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
	packagePHPUnit            = "phpunit/phpunit"
	msgNoManifest             = "the set goes by a composer.json, and there is none"
	msgNoMigration            = "composer.json has no version that a migration set is for"
)

var (
	// ErrNoManifest is given for a set such as @auto without a composer.json.
	ErrNoManifest = errors.New(msgNoManifest)
	// ErrNoMigration is given for a set of migrations when composer.json does not tell which.
	ErrNoMigration = errors.New(msgNoMigration)
)

// automatic are the sets that are others together, as far as composer.json tells which.
var automatic = map[string][]string{
	setAuto:      {setPERCS, setAutoPHPMigration},
	setAutoRisky: {setPERCSRisky, setAutoPHPMigrationRisky, setAutoPHPUnitMigration},
}

// migration is the set for the lowest version that a project takes of PHP or PHPUnit.
type migration struct {
	start, end string
}

var migrations = map[string]migration{
	setAutoPHPMigration:      {migrationsOfPHP, migrationEnd},
	setAutoPHPMigrationRisky: {migrationsOfPHP, migrationEndRisky},
	setAutoPHPUnitMigration:  {migrationsOfPHPUnit, migrationEndRisky},
}

// set gives the name of the newest set that is not for a newer version than the project takes.
func (m migration) set(manifest []byte) (string, error) {
	lowest, err := m.lowest(manifest)
	if errors.Is(err, composer.ErrNoRelease) {
		return token.TextNone, ErrNoMigration
	}
	if err != nil {
		return token.TextNone, err
	}
	var best string
	var newest composer.Release
	for name := range ruleSets() {
		v, ok := m.versionOf(name)
		if ok && v.Compare(lowest) <= 0 && (best == token.TextNone || v.Compare(newest) > 0) {
			best, newest = name, v
		}
	}
	if best == token.TextNone {
		return token.TextNone, ErrNoMigration
	}
	return best, nil
}

func (m migration) versionOf(set string) (composer.Release, bool) {
	text, starts := strings.CutPrefix(set, m.start)
	text, ends := strings.CutSuffix(text, m.end)
	major, minor, split := strings.Cut(text, migrationVersionSeparator)
	if !starts || !ends || !split {
		return composer.Release{}, false
	}
	a, errMajor := strconv.Atoi(major)
	b, errMinor := strconv.Atoi(minor)
	return composer.Release{Major: a, Minor: b}, errMajor == nil && errMinor == nil
}

func (m migration) lowest(manifest []byte) (composer.Release, error) {
	if manifest == nil {
		return composer.Release{}, ErrNoManifest
	}
	if m.start == migrationsOfPHP {
		of, err := composer.RequiresPHP(manifest)
		if err != nil {
			return composer.Release{}, err
		}
		return composer.Lowest(append(of.Required, of.Platform...))
	}
	of, err := composer.Requires(manifest, packagePHPUnit)
	if err != nil {
		return composer.Release{}, err
	}
	return composer.Lowest(of.Required)
}
