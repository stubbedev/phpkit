package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/internal/genfile"
)

const (
	phpstanRepo    = "phpstan/phpstan-src"
	phpstanVersion = "2.4.0"
	phpstanSHA256  = "984f3458ba8ae5c0af75fab49ae37936cb57fbcd18efb5eefedbae2563a2e473"
	phpstanLicense = "MIT"
	phpstanLock    = "composer.lock"
	php8Repo       = "phpstan/php-8-stubs"
	php8Version    = "0.4.48"
	php8SHA256     = "296027c913466305d1f41526e2b5f7234576a3b99a8453e5507513872f382b22"
	php8License    = "MIT"
	stormRepo      = "JetBrains/phpstorm-stubs"
	stormVersion   = "v2026.3.1"
	stormSHA256    = "bc314b51f35ac93d741d2d6ab076514554a2a53462f67eb7b02955f1171d1762"
	stormLicense   = "Apache-2.0"
	errLockRead    = "reading %s %s %s: %w"
	errUnlocked    = "%s %s %s locks no %s"
	errUnbundled   = "%s %s is commit %s, but %s %s bundles commit %s"
)

var (
	phpstan = genfile.Archive{Repo: phpstanRepo, Version: phpstanVersion, SHA256: phpstanSHA256, License: phpstanLicense}
	php8    = genfile.Archive{Repo: php8Repo, Version: php8Version, SHA256: php8SHA256, License: php8License}
	storm   = genfile.Archive{Repo: stormRepo, Version: stormVersion, SHA256: stormSHA256, License: stormLicense}
)

type composerLock struct {
	Packages []lockedPackage `json:"packages"`
}

type lockedPackage struct {
	Name   string `json:"name"`
	Source struct {
		Reference string `json:"reference"`
	} `json:"source"`
}

type pinned struct {
	archive genfile.Archive
	commit  string
}

func checkBundled(lock []byte, deps ...pinned) error {
	var parsed composerLock
	if err := json.Unmarshal(lock, &parsed); err != nil {
		return fmt.Errorf(errLockRead, phpstan.Repo, phpstan.Version, phpstanLock, err)
	}
	for _, dep := range deps {
		i := slices.IndexFunc(parsed.Packages, func(p lockedPackage) bool { return strings.EqualFold(p.Name, dep.archive.Repo) })
		if i < 0 {
			return fmt.Errorf(errUnlocked, phpstan.Repo, phpstan.Version, phpstanLock, dep.archive.Repo)
		}
		if locked := parsed.Packages[i].Source.Reference; locked != dep.commit {
			return fmt.Errorf(errUnbundled, dep.archive.Repo, dep.archive.Version, dep.commit, phpstan.Repo, phpstan.Version, locked)
		}
	}
	return nil
}
