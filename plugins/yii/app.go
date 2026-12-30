package yii

import (
	"errors"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/extension"
)

var ErrNotYii = errors.New(msgNotYii)

type relation struct {
	getter string
	model  string
	many   bool
}

type App struct {
	components  map[string][]string
	core        map[string]map[string]string
	definitions map[string]string
	identities  []string
	behaviors   map[string][]string
	relations   map[extension.Member]relation
	finders     map[string]string
	queries     map[string]string
}

func Discover(p plugins.Project) (*App, error) {
	yii2, yii3 := p.Installs(packageYii2), p.Installs(packageDI)
	if !yii2 && !yii3 {
		return nil, ErrNotYii
	}
	app := &App{
		components: map[string][]string{}, core: map[string]map[string]string{}, definitions: map[string]string{}, behaviors: map[string][]string{},
		relations: map[extension.Member]relation{}, finders: map[string]string{}, queries: map[string]string{},
	}
	r := newReader(p.Host.FS)
	if yii2 {
		app.readApplications(r, p.Autoload)
	}
	if yii3 {
		app.readDefinitions(r, p.Autoload, p.Packages)
	}
	app.scanSources(r, p.Sources)
	return app, r.close()
}

func appendNew(list []string, item string) []string {
	if slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, item) }) {
		return list
	}
	return append(list, strings.Clone(item))
}
