<?php

namespace Store\Providers;

use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\ServiceProvider;
use Store\Purifier;

class WingProvider extends ServiceProvider
{
    protected const FEATURES = [Lamp::class, Heater::class];

    private const SPEED = 'store.speed';

    protected $bells = ['bell.front' => 'Bell', 'bell.back' => 'Bell'];

    private Purifier $config;

    public function register()
    {
        app()->instance(static::class, $this);
        app()->singleton($this::class);
        $this->app->singleton($this->unread());
        foreach (self::FEATURES as $feature) {
            $this->app->singleton($feature, fn () => null);
        }
        foreach (array_merge($this->bells, ['bell.side' => 'Bell']) as $name => $bell) {
            $this->app->bind($name, $bell);
        }
        $this->app->beforeResolving(Lamp::class, function ($class, $parameters, $app) {
            $app->bind($class, fn () => $class::make());
        });
        Route::group($this->attributes(), function () {
            Route::get('/inside', fn () => null)->name('inside');
        });
    }

    private function attributes(): array
    {
        return ['as' => 'wings.', 'prefix' => 'wings'];
    }

    public function settings(array $rules, string $key): mixed
    {
        $config = Purifier::createDefault();
        foreach ($rules as $rule => $value) {
            $config->set($rule, $value);
            $this->config->set($rule, $value);
        }
        $rules['config'][$key] = true;
        $previous = [self::SPEED => 1];
        Config::set($previous);
        config(["store.lamps.$key" => true]);

        return config($key);
    }
}
