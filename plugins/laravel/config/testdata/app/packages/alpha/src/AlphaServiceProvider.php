<?php

namespace Alpha;

use Illuminate\Support\ServiceProvider;

class AlphaServiceProvider extends ServiceProvider
{
    private const DIR = __DIR__ . '/../config';

    protected string $file = 'alpha';

    public function register(): void
    {
        $this->mergeConfigFrom(self::DIR . '/' . $this->file . '.php', $this->file);
        $channels = dirname(__DIR__) . '/config/channels.php';
        $this->mergeConfigFrom($channels, 'logging.channels');
        foreach (['first', 'second'] as $name) {
            $this->merge($name, "alpha.{$name}");
        }
        $this->app->register(ExtraServiceProvider::class);
        if (! $this->app->configurationIsCached()) {
            config(['alpha.uncached' => true]);
        }
        if ($this->app->configurationIsCached()) {
            config(['alpha.cached' => true]);
        }
    }

    public function boot(): void
    {
        $this->replaceConfigRecursivelyFrom($this->path('deep'), 'alpha');
        config(['beta.seen_at_boot' => config('beta.is')]);
    }

    private function merge(string $file, string $key): void
    {
        $this->mergeConfigFrom($this->path($file), $key);
    }

    private function path(string $file): string
    {
        return static::DIR . "/{$file}.php";
    }
}
