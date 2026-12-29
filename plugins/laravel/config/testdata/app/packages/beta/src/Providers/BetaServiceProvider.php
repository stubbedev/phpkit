<?php

namespace Beta\Providers;

use Spatie\LaravelPackageTools\Package;
use Spatie\LaravelPackageTools\PackageServiceProvider;

class BetaServiceProvider extends PackageServiceProvider
{
    public function configurePackage(Package $package): void
    {
        $package->name('beta')->hasConfigFile('missing')->hasViews();
        $package->hasConfigFile(['beta', 'nested/deep', 'missing']);
    }

    public function packageRegistered(): void
    {
        config()->push('beta.list', 'b');
        config()->prepend('beta.list', 'z');
    }

    public function packageBooted(): void
    {
        $this->app['config']['beta.offset'] = 'set';
    }
}
