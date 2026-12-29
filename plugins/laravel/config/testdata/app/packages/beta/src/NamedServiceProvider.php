<?php

namespace Beta;

use Spatie\LaravelPackageTools\Package;
use Spatie\LaravelPackageTools\PackageServiceProvider;

class NamedServiceProvider extends PackageServiceProvider
{
    public static string $name = 'laravel-named';

    public function configurePackage(Package $package): void
    {
        $package->name(static::$name)->hasConfigFile();
    }
}
