<?php

namespace Spatie\LaravelPackageTools;

use Illuminate\Support\ServiceProvider;
use ReflectionClass;

abstract class PackageServiceProvider extends ServiceProvider
{
    protected Package $package;

    abstract public function configurePackage(Package $package): void;

    public function register()
    {
        $this->registeringPackage();
        $this->package = $this->newPackage();
        $this->package->setBasePath($this->getPackageBaseDir());
        $this->configurePackage($this->package);
        $this->registerPackageConfigs();
        $this->packageRegistered();

        return $this;
    }

    public function registeringPackage()
    {
    }

    public function newPackage(): Package
    {
        return new Package();
    }

    public function packageRegistered()
    {
    }

    public function boot()
    {
        $this->bootingPackage();
        $this->packageBooted();

        return $this;
    }

    public function bootingPackage()
    {
    }

    public function packageBooted()
    {
    }

    public function registerPackageConfigs(): self
    {
        foreach ($this->package->configFileNames as $configFileName) {
            $path = str_replace(['/', '\\'], DIRECTORY_SEPARATOR, $configFileName);
            $vendorConfig = $this->package->basePath("/../config/{$path}.php");
            if (is_file($vendorConfig)) {
                $this->mergeConfigFrom($vendorConfig, str_replace(['/', '\\'], '.', $configFileName));
            }
        }

        return $this;
    }

    protected function getPackageBaseDir(): string
    {
        $packageBaseDir = dirname((new ReflectionClass(get_class($this)))->getFileName());

        return str_ends_with($packageBaseDir, DIRECTORY_SEPARATOR . 'Providers') ? dirname($packageBaseDir) : $packageBaseDir;
    }
}
