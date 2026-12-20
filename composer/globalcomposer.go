package composer

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
)

func (l *locator) checkGlobalComposer(created config, manifestDir string) error {
	home, err := l.setting(keyHome)
	if err != nil {
		return err
	}
	realHome, err := physicalPath(l.host.FS, l.dir, home)
	if err != nil || realHome == manifestDir {
		return err
	}
	if l.globalManifest, err = l.homeFile(defaultManifest); err != nil {
		return err
	}
	data, found, err := readIfFile(l.host.FS, l.globalManifest)
	if err != nil || !found || checkSchema(data) != nil {
		return nil
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return fmt.Errorf(errDecoding, l.globalManifest, err)
	}
	var settings map[string]json.RawMessage
	if section, ok := top[configSection]; ok {
		if settings, _, err = phpArrayEntries(section); err != nil {
			return fmt.Errorf(errDecoding, l.globalManifest, err)
		}
	}
	if err := maps.Clone(created).merge(withoutHome(settings)); err != nil {
		return fmt.Errorf(errInFile, l.globalManifest, err)
	}
	if err := checkRootPackage(data, rootVersion{globalRootVersion, true}); errors.Is(err, errRootTypeError) {
		return fmt.Errorf(errInFile, l.globalManifest, err)
	}
	return nil
}

func withoutHome(settings map[string]json.RawMessage) map[string]json.RawMessage {
	settings = maps.Clone(settings)
	delete(settings, keyHome)
	return settings
}
