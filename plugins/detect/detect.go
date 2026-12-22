// Package detect picks the plugins of the frameworks and libraries Composer
// installed. It links every plugin, so a program that wants one of them writes
// its session.Framework instead.
package detect

import (
	"errors"
	"fmt"
	"slices"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/composer"
	discovery "github.com/stubbedev/phpkit/laravel"
	"github.com/stubbedev/phpkit/plugins/assert"
	"github.com/stubbedev/phpkit/plugins/cakephp"
	"github.com/stubbedev/phpkit/plugins/codeigniter"
	"github.com/stubbedev/phpkit/plugins/doctrine"
	"github.com/stubbedev/phpkit/plugins/drupal"
	"github.com/stubbedev/phpkit/plugins/laminas"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/magento"
	"github.com/stubbedev/phpkit/plugins/mockery"
	"github.com/stubbedev/phpkit/plugins/nette"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/plugins/prophecy"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/wordpress"
	"github.com/stubbedev/phpkit/plugins/yii"
	"github.com/stubbedev/phpkit/session"
)

type Plugin uint8

const (
	Assert Plugin = iota
	CakePHP
	CodeIgniter
	Doctrine
	Drupal
	Laminas
	Laravel
	Magento
	Mockery
	Nette
	PHPUnit
	Prophecy
	Symfony
	WordPress
	Yii
	numPlugins
)

const (
	nameAssert      = "assert"
	nameCakePHP     = "cakephp"
	nameCodeIgniter = "codeigniter"
	nameDoctrine    = "doctrine"
	nameDrupal      = "drupal"
	nameLaminas     = "laminas"
	nameLaravel     = "laravel"
	nameMagento     = "magento"
	nameMockery     = "mockery"
	nameNette       = "nette"
	namePHPUnit     = "phpunit"
	nameProphecy    = "prophecy"
	nameSymfony     = "symfony"
	nameWordPress   = "wordpress"
	nameYii         = "yii"

	packageWebmozart      = "webmozart/assert"
	packageBeberlei       = "beberlei/assert"
	packageCakePHP        = "cakephp/cakephp"
	packageCodeIgniter    = "codeigniter4/framework"
	packageORM            = "doctrine/orm"
	packageODM            = "doctrine/mongodb-odm"
	packageDrupal         = "drupal/core"
	packageServiceManager = "laminas/laminas-servicemanager"
	packageMagento        = "magento/framework"
	packageMockery        = "mockery/mockery"
	packageNetteDI        = "nette/di"
	packageNetteComponent = "nette/component-model"
	packagePHPUnit        = "phpunit/phpunit"
	packageProphecy       = "phpspec/prophecy"
	packageSymfony        = "symfony/framework-bundle"
	packageWordPressCore  = "johnpbloch/wordpress-core"
	packageWordPressFull  = "roots/wordpress-full"
	packageWordPressBare  = "roots/wordpress-no-content"

	errPlugin = "%s: %w"
)

type spec struct {
	name     string
	packages []string
	discover session.Framework
}

var specs = [numPlugins]spec{
	Assert:      {nameAssert, []string{packageWebmozart, packageBeberlei}, library(assert.Plugin)},
	CakePHP:     {nameCakePHP, []string{packageCakePHP}, discoverCakePHP},
	CodeIgniter: {nameCodeIgniter, []string{packageCodeIgniter}, discoverCodeIgniter},
	Doctrine:    {nameDoctrine, []string{packageORM, packageODM}, discoverDoctrine},
	Drupal:      {nameDrupal, []string{packageDrupal}, discoverDrupal},
	Laminas:     {nameLaminas, []string{packageServiceManager}, discoverLaminas},
	Laravel:     {nameLaravel, []string{discovery.FrameworkPackage}, discoverLaravel},
	Magento:     {nameMagento, []string{packageMagento}, discoverMagento},
	Mockery:     {nameMockery, []string{packageMockery}, library(mockery.Plugin)},
	Nette:       {nameNette, []string{packageNetteDI, packageNetteComponent}, discoverNette},
	PHPUnit:     {namePHPUnit, []string{packagePHPUnit}, library(phpunit.Plugin)},
	Prophecy:    {nameProphecy, []string{packageProphecy}, library(prophecy.Plugin)},
	Symfony:     {nameSymfony, []string{packageSymfony}, discoverSymfony},
	WordPress:   {nameWordPress, []string{packageWordPressCore, packageWordPressFull, packageWordPressBare}, discoverWordPress},
	Yii:         {nameYii, []string{yii.PackageYii2, yii.PackageDI}, discoverYii},
}

func (p Plugin) String() string { return specs[p].name }

type choice uint8

const (
	ifInstalled choice = iota
	always
	never
)

// Selection says which plugins to use.
type Selection struct {
	choices [numPlugins]choice
}

// Installed selects the plugins whose packages Composer installed.
func Installed() Selection { return Selection{} }

// With also selects plugins, installed or not.
func (s Selection) With(plugins ...Plugin) Selection { return s.choosing(always, plugins) }

// Without leaves plugins out, installed or not.
func (s Selection) Without(plugins ...Plugin) Selection { return s.choosing(never, plugins) }

func (s Selection) choosing(c choice, plugins []Plugin) Selection {
	for _, p := range plugins {
		s.choices[p] = c
	}
	return s
}

func (s Selection) selects(p Plugin, packages []composer.Package) bool {
	if s.choices[p] != ifInstalled {
		return s.choices[p] == always
	}
	return slices.ContainsFunc(packages, func(installed composer.Package) bool {
		return slices.Contains(specs[p].packages, installed.Name)
	})
}

// Frameworks gives the selection to session.Open.
func (s Selection) Frameworks() []session.Framework {
	out := make([]session.Framework, numPlugins)
	for p := range numPlugins {
		out[p] = func(d session.Discovery) (session.Facts, error) {
			if !s.selects(p, d.Packages) {
				return session.Facts{}, nil
			}
			facts, err := specs[p].discover(d)
			if err != nil {
				return session.Facts{}, fmt.Errorf(errPlugin, p, err)
			}
			return facts, nil
		}
	}
	return out
}

func library(plugin func(*codex.Codebase) analyzer.Plugin) session.Framework {
	return func(session.Discovery) (session.Facts, error) { return session.Facts{Plugin: plugin}, nil }
}

func with[App any](plugin func(*codex.Codebase, App) analyzer.Plugin, app App) func(*codex.Codebase) analyzer.Plugin {
	return func(cb *codex.Codebase) analyzer.Plugin { return plugin(cb, app) }
}

func discoverCakePHP(d session.Discovery) (session.Facts, error) {
	app, err := cakephp.Discover(d.Host.FS, d.Autoload, d.Sources)
	return session.Facts{Plugin: with(cakephp.Plugin, app)}, err
}

func discoverCodeIgniter(d session.Discovery) (session.Facts, error) {
	app, err := codeigniter.Discover(d.Host.FS, d.Sources)
	return session.Facts{Plugin: with(codeigniter.Plugin, app)}, err
}

func discoverDoctrine(d session.Discovery) (session.Facts, error) {
	mapping, err := doctrine.Discover(d.Host.FS, d.Sources)
	return session.Facts{Plugin: with(doctrine.Plugin, mapping)}, err
}

func discoverDrupal(d session.Discovery) (session.Facts, error) {
	site, err := drupal.Discover(d.Host.FS, d.Autoload)
	if err != nil {
		return session.Facts{}, err
	}
	sources, err := site.Sources(d.Host.FS)
	return session.Facts{Sources: sources, Plugin: with(drupal.Plugin, site)}, errors.Join(err, site.Register(d.Autoload))
}

func discoverLaminas(d session.Discovery) (session.Facts, error) {
	app, err := laminas.Discover(d.Host.FS, d.Autoload)
	return session.Facts{Plugin: with(laminas.Plugin, app)}, err
}

func discoverLaravel(d session.Discovery) (session.Facts, error) {
	aliases, err := discovery.DiscoverWith(d.Host.FS, d.Autoload, d.Host.Environ.Lookup, d.Packages)
	if err != nil {
		return session.Facts{}, err
	}
	app, err := laravel.Discover(d.Host.FS, d.Autoload, d.Sources, d.Version)
	return session.Facts{
		Declared: []session.Source{{Path: discovery.Path, Src: aliases.Source()}},
		Plugin:   func(cb *codex.Codebase) analyzer.Plugin { return laravel.Plugin(cb, app) },
	}, err
}

func discoverMagento(d session.Discovery) (session.Facts, error) {
	app, err := magento.Discover(d.Host.FS, d.Autoload)
	return session.Facts{Classes: app.Classes, Plugin: with(magento.Plugin, app)}, err
}

func discoverNette(d session.Discovery) (session.Facts, error) {
	app, err := nette.Discover(d.Host.FS, d.Autoload)
	return session.Facts{Plugin: with(nette.Plugin, app)}, err
}

func discoverSymfony(d session.Discovery) (session.Facts, error) {
	app, err := symfony.Discover(symfony.Project{FS: d.Host.FS, Autoload: d.Autoload, Sources: d.Sources})
	return session.Facts{Plugin: with(symfony.Plugin, app)}, err
}

func discoverWordPress(d session.Discovery) (session.Facts, error) {
	site, err := wordpress.Discover(d.Host.FS, d.Sources)
	if err != nil {
		return session.Facts{}, err
	}
	stubs, err := site.Stubs(wordpress.Core | wordpress.WooCommerce)
	declared := make([]session.Source, len(stubs))
	for i, stub := range stubs {
		declared[i] = session.Source{Path: stub.Path, Src: stub.Source}
	}
	return session.Facts{Declared: declared, Excludes: site.Excludes(), LoadOrder: site.LoadOrder(), Plugin: with(wordpress.Plugin, site)}, err
}

func discoverYii(d session.Discovery) (session.Facts, error) {
	app, err := yii.Discover(d.Host.FS, d.Autoload, d.Sources)
	return session.Facts{Plugin: with(yii.Plugin, app)}, err
}
