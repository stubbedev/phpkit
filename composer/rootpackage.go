package composer

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	keyName                = "name"
	linkRequire            = "require"
	linkConflict           = "conflict"
	linkProvide            = "provide"
	linkReplace            = "replace"
	linkRequireDev         = "require-dev"
	unnamedRootPackage     = "__root__"
	packageJSONSuffix      = ".json"
	platformPackagePattern = `^(?:php(?:-64bit|-ipv6|-zts|-debug)?|hhvm|(?:ext|lib)-[a-z0-9](?:[_.-]?[a-z0-9]+)*|composer(?:-(?:plugin|runtime)-api)?)\z`
	packageNamePattern     = `^[a-z0-9](?:[_.-]?[a-z0-9]+)*/[a-z0-9](?:(?:[_.]|-{1,2})?[a-z0-9]+)*\z`
	reservedPackageNames   = "nul con prn aux com1 com2 com3 com4 com5 com6 com7 com8 com9 lpt1 lpt2 lpt3 lpt4 lpt5 lpt6 lpt7 lpt8 lpt9"
)

var (
	platformPackage = regexp.MustCompile(platformPackagePattern)
	packageName     = regexp.MustCompile(packageNamePattern)
	reservedNames   = strings.Fields(reservedPackageNames)
	linkTypes       = []string{linkRequire, linkConflict, linkProvide, linkReplace, linkRequireDev}
	requireTypes    = []string{linkRequire, linkRequireDev}
)

func checkRootPackage(data []byte) error {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return err
	}
	name := unnamedRootPackage
	if raw, ok := top[keyName]; ok {
		if err := json.Unmarshal(raw, &name); err != nil {
			return err
		}
		if err := packageNamingError(name); err != nil {
			return fmt.Errorf(errRootName, err, ErrRootPackage)
		}
	}
	links := make(map[string]map[string]json.RawMessage, len(linkTypes))
	for _, linkType := range linkTypes {
		raw, ok := top[linkType]
		if !ok {
			continue
		}
		var targets map[string]json.RawMessage
		if err := json.Unmarshal(raw, &targets); err != nil {
			return err
		}
		links[linkType] = targets
	}
	for _, linkType := range requireTypes {
		for target := range links[linkType] {
			if token.ToLowerASCII(target) == name {
				return fmt.Errorf(errSelfRequire, name, linkType, ErrRootPackage)
			}
		}
	}
	for _, linkType := range linkTypes {
		for _, target := range slices.Sorted(maps.Keys(links[linkType])) {
			if err := packageNamingError(target); err != nil {
				return fmt.Errorf(errLinkName, linkType, err, ErrRootPackage)
			}
		}
	}
	return nil
}

func packageNamingError(name string) error {
	lower := token.ToLowerASCII(name)
	switch {
	case platformPackage.MatchString(lower):
		return nil
	case !packageName.MatchString(lower):
		return fmt.Errorf(errPackageName, name, msgPackageNameForm)
	}
	vendor, pkg, _ := strings.Cut(lower, slash)
	switch {
	case slices.Contains(reservedNames, vendor) || slices.Contains(reservedNames, pkg):
		return fmt.Errorf(errPackageName, name, msgPackageNameReserved)
	case strings.HasSuffix(name, packageJSONSuffix):
		return fmt.Errorf(errPackageName, name, msgPackageNameJSON)
	case lower != name:
		return fmt.Errorf(errPackageName, name, msgPackageNameUpper)
	}
	return nil
}
