// Package all lists every plugin. It links them all, so a program that wants a
// few names those instead.
package all

import (
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/assert"
	"github.com/stubbedev/phpkit/plugins/behat"
	"github.com/stubbedev/phpkit/plugins/cakephp"
	"github.com/stubbedev/phpkit/plugins/codeception"
	"github.com/stubbedev/phpkit/plugins/codeigniter"
	"github.com/stubbedev/phpkit/plugins/doctrine"
	"github.com/stubbedev/phpkit/plugins/drupal"
	"github.com/stubbedev/phpkit/plugins/laminas"
	"github.com/stubbedev/phpkit/plugins/larastan"
	"github.com/stubbedev/phpkit/plugins/laravel"
	"github.com/stubbedev/phpkit/plugins/magento"
	"github.com/stubbedev/phpkit/plugins/mockery"
	"github.com/stubbedev/phpkit/plugins/nette"
	"github.com/stubbedev/phpkit/plugins/pest"
	"github.com/stubbedev/phpkit/plugins/phpspec"
	"github.com/stubbedev/phpkit/plugins/phpunit"
	"github.com/stubbedev/phpkit/plugins/prophecy"
	"github.com/stubbedev/phpkit/plugins/scripts"
	"github.com/stubbedev/phpkit/plugins/shopware"
	"github.com/stubbedev/phpkit/plugins/symfony"
	"github.com/stubbedev/phpkit/plugins/twig"
	"github.com/stubbedev/phpkit/plugins/wordpress"
	"github.com/stubbedev/phpkit/plugins/yii"
)

// Plugins gives every plugin. Each applies to the projects that install its
// packages.
func Plugins() plugins.Set {
	return plugins.Set{
		assert.Plugin(), behat.Plugin(), cakephp.Plugin(), codeception.Plugin(), codeigniter.Plugin(), doctrine.Plugin(), drupal.Plugin(), laminas.Plugin(), larastan.Plugin(), laravel.Plugin(),

		magento.Plugin(), mockery.Plugin(), nette.Plugin(), pest.Plugin(), phpspec.Plugin(), phpunit.Plugin(), prophecy.Plugin(), scripts.Plugin(), shopware.Plugin(), symfony.Plugin(), wordpress.Plugin(), twig.Plugin(), yii.Plugin(),
	}
}
