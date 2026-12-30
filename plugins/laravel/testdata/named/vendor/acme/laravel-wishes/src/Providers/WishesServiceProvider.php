<?php

namespace Acme\Wishes\Providers;

use App\View\Components\Alert;
use Spatie\LaravelPackageTools\Package;
use Spatie\LaravelPackageTools\PackageServiceProvider;

class WishesServiceProvider extends PackageServiceProvider
{
    public function configurePackage(Package $package): void
    {
        $package->name('laravel-wishes')->hasViews()->hasViewComponents('wish', Alert::class);
    }
}
