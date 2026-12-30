<?php

namespace Spatie\LaravelPackageTools;

use Illuminate\Support\ServiceProvider;

abstract class PackageServiceProvider extends ServiceProvider
{
    abstract public function configurePackage(Package $package): void;
}
