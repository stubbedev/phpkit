package composer

import "errors"

var (
	ErrFormat       = errors.New(msgFormat)
	ErrRule         = errors.New(msgRule)
	ErrManifestDir  = errors.New(msgManifestDir)
	ErrSetting      = errors.New(msgSetting)
	errNotGenerated = errors.New(msgNotGenerated)
)

const (
	msgFormat       = "not in the form Composer writes"
	msgNotGenerated = "no generated autoload maps"
	msgRule         = "not a rule Composer's ClassLoader accepts"
	msgManifestDir  = "a directory where Composer needs a composer.json"
	msgSetting      = "not a config setting phpkit evaluates as Composer does"
)

const (
	errDecoding     = "decoding %s: %w"
	errNotMap       = "%s does not return a constant array: %w"
	errEntry        = "%s: entry %q: %w"
	errNotAbsolute  = "project dir %s is not an absolute path"
	errManifestDir  = "environment variable %s names %s: %w"
	errPrefix       = "PSR-4 prefix %q does not end with a namespace separator: %w"
	errRelativeDir  = "dir %s of PSR-4 prefix %q is not an absolute path: %w"
	errRelativeFile = "file %s of class %s is not an absolute path: %w"

	errSettingCycle       = "config setting %s refers to itself: %w"
	errSettingUnset       = "config setting %s is not set: %w"
	errSettingUnevaluated = "config setting %s is not a string or path setting: %w"
	errSettingNoHome      = "config setting %s needs the Composer home directory, which is not found: %w"
	errSettingValue       = "config setting %s holds %s: %w"
)
